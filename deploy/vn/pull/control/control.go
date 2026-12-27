package control

import (
	_ "embed"
	"fmt"
	"slices"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

var (
	//go:embed policy.json
	policyFile []byte
	//go:embed allowed_signers
	allowedSignersFile []byte
	//go:embed versions.json
	versionsFile []byte
)

func AllowedSigners() []byte { return slices.Clone(allowedSignersFile) }

func Policy() (protocol.Policy, error) {
	policy, err := protocol.Decode[protocol.Policy](policyFile)
	if err != nil {
		return protocol.Policy{}, fmt.Errorf("control: policy.json: %w", err)
	}
	return policy, nil
}

func PolicyHash() (protocol.Hash, error) {
	return protocol.HashOf(protocol.PolicyFiles{
		AllowedSigners: protocol.HashBytes(allowedSignersFile),
		Policy:         protocol.HashBytes(policyFile),
	})
}

func Version() (uint64, error) {
	versions, err := protocol.Decode[protocol.ControlVersions](versionsFile)
	if err != nil {
		return 0, fmt.Errorf("control: versions.json: %w", err)
	}
	if len(versions) == 0 {
		return 0, nil
	}
	return uint64(versions[len(versions)-1].Version), nil
}
