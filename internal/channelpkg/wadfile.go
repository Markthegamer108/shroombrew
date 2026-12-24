package channelpkg

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/wadpatch"
)

// PackageWAD rebuilds the installable WAD of a stored package in memory.
// Prefer WritePackageWAD for HTTP responses so encrypted contents are streamed
// one at a time instead of assembling the complete WAD in RAM.
func PackageWAD(root, title string) ([]byte, error) {
	var out bytes.Buffer
	if err := WritePackageWAD(root, title, &out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// WriteRecipeWAD streams a recipe package's installable WAD.
func WriteRecipeWAD(root, recipeID string, dst io.Writer) error {
	m, err := LoadRecipe(root, recipeID)
	if err != nil {
		return err
	}
	return writeWAD(root, m, dst)
}

// WritePackageWAD writes the same certificate chain, ticket, TMD and
// encrypted contents that the console receives as a valid installable WAD.
func WritePackageWAD(root, title string, dst io.Writer) error {
	m, err := Load(root, title)
	if err != nil {
		return err
	}
	return writeWAD(root, m, dst)
}

func writeWAD(root string, m Manifest, dst io.Writer) error {
	if m.Kind == "installer" {
		return errors.New("SD installer packages are not WADs for the Wii Menu")
	}
	dir, err := PackageDir(root, m)
	if err != nil {
		return err
	}
	read := func(name string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, name)) }
	certs, err := read("certs.bin")
	if err != nil {
		return err
	}
	ticket, err := read("ticket.bin")
	if err != nil {
		return err
	}
	storedTMD, err := read("tmd")
	if err != nil {
		return err
	}
	n, err := TMDSize(storedTMD)
	if err != nil {
		return err
	}
	tmd, err := wadpatch.ParseTMD(storedTMD[:n])
	if err != nil {
		return err
	}
	if len(tmd.Records) != len(m.Contents) {
		return errors.New("package contents do not match its TMD")
	}
	regionSize := wadpatch.ContentRegionSize(tmd.Records)
	if regionSize > 0xffffffff {
		return errors.New("WAD content region is too large")
	}
	return wadpatch.WriteWAD(dst, wadpatch.WADSectionSource{
		Type:        [2]byte{'I', 's'},
		Cert:        certs,
		Ticket:      ticket,
		TMD:         storedTMD[:n],
		ContentSize: uint32(regionSize),
		WriteContent: func(w io.Writer) (int64, error) {
			var total int64
			for i, rec := range tmd.Records {
				name := fmt.Sprintf("%08x", rec.ID)
				if !strings.EqualFold(name, m.Contents[i]) {
					return total, errors.New("package contents do not match its TMD")
				}
				content, err := os.Open(filepath.Join(dir, name))
				if err != nil {
					return total, err
				}
				encLen := int64((rec.Size + 15) &^ uint64(15))
				start := total
				st, err := content.Stat()
				if err != nil {
					content.Close()
					return total, err
				}
				if st.Size() != encLen {
					content.Close()
					return total, fmt.Errorf("encrypted content %s has unexpected size", name)
				}
				n, copyErr := io.CopyN(w, content, encLen)
				closeErr := content.Close()
				total += n
				if copyErr != nil {
					return total, copyErr
				}
				if closeErr != nil {
					return total, closeErr
				}
				if i < len(tmd.Records)-1 {
					next := int64((uint64(start) + rec.Size + 63) &^ uint64(63))
					pad := next - total
					if pad < 0 {
						return total, errors.New("invalid package content alignment")
					}
					if pad > 0 {
						n, err := w.Write(make([]byte, pad))
						total += int64(n)
						if err != nil {
							return total, err
						}
					}
				}
			}
			return total, nil
		},
	})
}
