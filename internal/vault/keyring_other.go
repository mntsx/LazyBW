//go:build !linux

package vault

import "errors"

func createKernelSource(_ *[64]byte) (SecretKeySource, error) {
	return nil, errors.New("Linux Kernel Keyring is unavailable")
}
