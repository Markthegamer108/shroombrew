package wadpatch

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha1"
	"encoding/binary"
	"math/big"
)

// ensureTicketAccepted re-signs a ticket that a console would refuse. IOS
// takes a ticket with Nintendo's own signature or a fakesigned one (no
// signature, hash starting with 00). Some published tickets are neither:
// WiiLink's for Kirby TV has another ticket's signature, ReviveMii's for
// YouTube none and a hash that does not fit. The title would be prepared and
// then fail on the console.
func ensureTicketAccepted(title *Title) error {
	if title.Ticket.IsFakesigned() || ticketGenuine(title.CertChain, title.Ticket.Dump()) {
		return nil
	}
	return title.Ticket.Fakesign()
}

// ticketGenuine checks a ticket's signature with the ticket certificate from
// the title's chain.
func ticketGenuine(chain, ticket []byte) bool {
	const sigRSA2048 = 0x10001
	if len(ticket) < ticketSize || binary.BigEndian.Uint32(ticket) != sigRSA2048 {
		return false
	}
	issuer := bytes.TrimRight(ticket[0x140:0x180], "\x00")
	name := issuer[bytes.LastIndexByte(issuer, '-')+1:]
	// Certificates: signature, then issuer (64), key type (4), name (64),
	// key ID (4), RSA-2048 modulus (256) and exponent (4).
	for at := 0; at+4 <= len(chain); {
		var body int
		switch binary.BigEndian.Uint32(chain[at:]) {
		case 0x10000:
			body = at + 0x240
		case sigRSA2048:
			body = at + 0x140
		default:
			return false
		}
		if body+0x88+0x104 > len(chain) {
			return false
		}
		size := 0x100
		switch binary.BigEndian.Uint32(chain[body+0x40:]) {
		case 0:
			size = 0x200
		case 1:
		default:
			return false
		}
		if size == 0x100 && bytes.Equal(bytes.TrimRight(chain[body+0x44:body+0x84], "\x00"), name) {
			key := &rsa.PublicKey{N: new(big.Int).SetBytes(chain[body+0x88 : body+0x188]), E: int(binary.BigEndian.Uint32(chain[body+0x188:]))}
			sum := sha1.Sum(ticket[ticketSignedStart:ticketSize])
			return rsa.VerifyPKCS1v15(key, crypto.SHA1, sum[:], ticket[4:0x104]) == nil
		}
		at = body + (0x88+size+4+0x34+63)&^63
	}
	return false
}
