// sbseal seals files and database values for the Shroombrew operator.
//
//	sbseal keygen KEYFILE           make a key pair; prints the public key
//	sbseal pub KEYFILE              print the public key of a private key
//	sbseal seal PUBFILE < in > out  encrypt (needs only the public key)
//	sbseal open KEYFILE < in > out  decrypt (needs the private key)
//	sbseal value KEYFILE sb1:...    decrypt one sealed database value
//
// The private key never belongs on the server. A sealed backup can only be
// opened with it, so keep a second copy somewhere safe: without it, sealed
// backups cannot be restored.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/seal"
)

func readKey(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func run(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: sbseal keygen|pub|seal|open|value FILE [value]")
	}
	cmd, file := args[0], args[1]
	switch cmd {
	case "keygen":
		key, err := seal.GenerateKey()
		if err != nil {
			return err
		}
		f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return fmt.Errorf("%w (an existing key is never replaced)", err)
		}
		if _, err = fmt.Fprintln(f, key.String()); err != nil {
			f.Close()
			return err
		}
		if err = f.Close(); err != nil {
			return err
		}
		fmt.Println(key.Public().String())
		return nil
	case "pub", "open", "value":
		text, err := readKey(file)
		if err != nil {
			return err
		}
		key, err := seal.ParsePrivateKey(text)
		if err != nil {
			return err
		}
		switch cmd {
		case "pub":
			fmt.Println(key.Public().String())
			return nil
		case "value":
			if len(args) < 3 {
				return errors.New("usage: sbseal value KEYFILE sb1:...")
			}
			v, err := seal.OpenValue(args[2], key)
			if err == nil {
				fmt.Println(v)
			}
			return err
		}
		out := bufio.NewWriterSize(os.Stdout, 1<<20)
		if err = seal.Open(out, bufio.NewReaderSize(os.Stdin, 1<<20), key); err != nil {
			return err
		}
		return out.Flush()
	case "seal":
		text, err := readKey(file)
		if err != nil {
			return err
		}
		pub, err := seal.ParsePublicKey(text)
		if err != nil {
			return err
		}
		out := bufio.NewWriterSize(os.Stdout, 1<<20)
		if err = seal.Seal(out, bufio.NewReaderSize(os.Stdin, 1<<20), pub); err != nil {
			return err
		}
		return out.Flush()
	}
	return fmt.Errorf("unknown command %q", cmd)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "sbseal:", err)
		os.Exit(1)
	}
}
