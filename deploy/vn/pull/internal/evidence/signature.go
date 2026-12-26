package evidence

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"strings"

	"golang.org/x/crypto/ssh"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	signatureHeader = "gpgsig "
	otherSignature  = "gpgsig-sha256"
	armorBegin      = "-----BEGIN SSH SIGNATURE-----"
	armorEnd        = "-----END SSH SIGNATURE-----"
	signatureMagic  = "SSHSIG"
	gitNamespace    = "git"
)

var errSigners = errors.New("allowed signers are malformed")

func (r repository) signedBy(ctx context.Context, commit protocol.SHA, signers []byte) error {
	if err := r.has(ctx, commit); err != nil {
		return err
	}
	raw, err := r.git(ctx, "cat-file", "commit", string(commit))
	if err != nil {
		return unavailable("source repository", err)
	}
	keys, err := enrolledKeys(signers)
	if err != nil {
		return refused("%s", err)
	}
	payload, armored, err := splitSignature(raw)
	if err != nil {
		return refused("the coordinator commit: %s", err)
	}
	if err := verifySignature(keys, payload, armored); err != nil {
		return refused("the coordinator commit: %s", err)
	}
	return nil
}

func enrolledKeys(file []byte) ([]ssh.PublicKey, error) {
	var keys []ssh.PublicKey
	for line := range strings.Lines(string(file)) {
		fields := strings.Split(strings.TrimSuffix(line, "\n"), " ")
		if len(fields) != 4 || fields[0] == "" || fields[1] != `namespaces="git"` {
			return nil, errSigners
		}
		raw, err := base64.StdEncoding.Strict().DecodeString(fields[3])
		if err != nil {
			return nil, errSigners
		}
		key, err := ssh.ParsePublicKey(raw)
		if err != nil || key.Type() != fields[2] {
			return nil, errSigners
		}
		keys = append(keys, key)
	}
	if len(keys) == 0 {
		return nil, errSigners
	}
	return keys, nil
}

func splitSignature(commit []byte) (payload []byte, armored string, err error) {
	header, body, ok := bytes.Cut(commit, []byte("\n\n"))
	if !ok {
		return nil, "", errors.New("no message")
	}
	var kept, signature []string
	inside, signatures := false, 0
	for line := range strings.SplitSeq(string(header), "\n") {
		if inside && strings.HasPrefix(line, " ") {
			signature = append(signature, line[1:])
			continue
		}
		inside = false
		if strings.HasPrefix(line, otherSignature) {
			return nil, "", errors.New("unexpected signature header")
		}
		if value, found := strings.CutPrefix(line, signatureHeader); found {
			inside = true
			signatures++
			signature = append(signature, value)
			continue
		}
		kept = append(kept, line)
	}
	switch signatures {
	case 0:
		return nil, "", errors.New("no signature")
	case 1:
		return append([]byte(strings.Join(kept, "\n")+"\n\n"), body...), strings.Join(signature, "\n"), nil
	default:
		return nil, "", errors.New("more than one signature")
	}
}

type signatureBlob struct {
	Magic         [6]byte
	Version       uint32
	PublicKey     []byte
	Namespace     string
	Reserved      string
	HashAlgorithm string
	Signature     []byte
}

type signedBlob struct {
	Magic         [6]byte
	Namespace     string
	Reserved      string
	HashAlgorithm string
	Hash          []byte
}

func verifySignature(keys []ssh.PublicKey, payload []byte, armored string) error {
	blob, err := parseSignature(armored)
	if err != nil {
		return err
	}
	var hash []byte
	switch blob.HashAlgorithm {
	case "sha256":
		sum := sha256.Sum256(payload)
		hash = sum[:]
	case "sha512":
		sum := sha512.Sum512(payload)
		hash = sum[:]
	default:
		return errors.New("unknown signature hash")
	}
	var signature ssh.Signature
	if err := ssh.Unmarshal(blob.Signature, &signature); err != nil {
		return errors.New("malformed signature")
	}
	if signature.Format == ssh.KeyAlgoRSA {
		return errors.New("a signature with SHA-1")
	}
	signed := ssh.Marshal(signedBlob{blob.Magic, blob.Namespace, blob.Reserved, blob.HashAlgorithm, hash})
	for _, key := range keys {
		if bytes.Equal(key.Marshal(), blob.PublicKey) {
			if err := key.Verify(signed, &signature); err != nil {
				return errors.New("the signature is wrong")
			}
			return nil
		}
	}
	return errors.New("the signing key is not enrolled")
}

func parseSignature(armored string) (signatureBlob, error) {
	var blob signatureBlob
	text, begins := strings.CutPrefix(strings.TrimSuffix(armored, "\n"), armorBegin+"\n")
	text, ends := strings.CutSuffix(text, "\n"+armorEnd)
	if !begins || !ends {
		return blob, errors.New("not an SSH signature")
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(strings.ReplaceAll(text, "\n", ""))
	if err != nil || ssh.Unmarshal(raw, &blob) != nil {
		return blob, errors.New("malformed signature")
	}
	if string(blob.Magic[:]) != signatureMagic || blob.Version != 1 || blob.Namespace != gitNamespace || blob.Reserved != "" {
		return blob, errors.New("the signature is for another purpose")
	}
	return blob, nil
}
