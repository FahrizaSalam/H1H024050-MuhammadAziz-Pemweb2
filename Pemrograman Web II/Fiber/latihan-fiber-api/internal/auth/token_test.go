package auth_test

import (
	"testing"

	"latihan-fiber-api/internal/auth"
)

func TestTerbitkanDanPeriksaToken(t *testing.T) {
	rahasia := "rahasia-pengujian-yang-cukup-panjang"
	token, err := auth.TerbitkanToken(42, "admin", rahasia, 60)
	if err != nil {
		t.Fatalf("gagal menerbitkan token: %v", err)
	}

	klaim, err := auth.PeriksaToken(token, rahasia)
	if err != nil {
		t.Fatalf("gagal memeriksa token valid: %v", err)
	}

	if klaim.Subject != "42" {
		t.Errorf("subject diharapkan '42', diperoleh '%s'", klaim.Subject)
	}

	if klaim.Peran != "admin" {
		t.Errorf("peran diharapkan 'admin', diperoleh '%s'", klaim.Peran)
	}

	if _, err := auth.PeriksaToken(token, "kunci-salah"); err == nil {
		t.Errorf("token seharusnya ditolak dengan kunci rahasia yang salah")
	}

	tokenKadaluarsa, err := auth.TerbitkanToken(42, "admin", rahasia, -5)
	if err != nil {
		t.Fatalf("gagal membuat token kedaluwarsa: %v", err)
	}

	if _, err := auth.PeriksaToken(tokenKadaluarsa, rahasia); err == nil {
		t.Errorf("token kedaluwarsa seharusnya ditolak")
	}
}
