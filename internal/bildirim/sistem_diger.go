//go:build !windows && !linux && !darwin

package bildirim

import "context"

func sistemGonder(_ context.Context, _ SistemSecenekleri, _ Bildirim) error {
	return nil
}
