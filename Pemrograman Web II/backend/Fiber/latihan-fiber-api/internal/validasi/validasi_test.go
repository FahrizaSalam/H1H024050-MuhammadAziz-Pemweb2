package validasi_test

import (
	"testing"

	"latihan-fiber-api/internal/validasi"
)

type contohMahasiswa struct {
	Nim      string  `validate:"required,min=5,max=20,nim_format"`
	Email    string  `validate:"required,email"`
	Angkatan int     `validate:"required,gte=2000,lte=2100"`
	Ipk      float64 `validate:"gte=0,lte=4"`
}

func TestValidasiNimFormatDanAtribut(t *testing.T) {
	kasus := []struct {
		nama       string
		data       contohMahasiswa
		harusValid bool
	}{
		{
			nama:       "Data valid dengan NIM UNSOED (H1H024050)",
			data:       contohMahasiswa{Nim: "H1H024050", Email: "aziz@unsoed.ac.id", Angkatan: 2024, Ipk: 3.85},
			harusValid: true,
		},
		{
			nama:       "Data valid dengan NIM H diikuti angka (H123456)",
			data:       contohMahasiswa{Nim: "H123456", Email: "eko@unsoed.ac.id", Angkatan: 2025, Ipk: 3.55},
			harusValid: true,
		},
		{
			nama:       "NIM diawali H tetapi tanpa angka akhir",
			data:       contohMahasiswa{Nim: "HABCDE", Email: "aziz@unsoed.ac.id", Angkatan: 2024, Ipk: 3.5},
			harusValid: false,
		},
		{
			nama:       "NIM tanpa huruf H",
			data:       contohMahasiswa{Nim: "12345678", Email: "aziz@unsoed.ac.id", Angkatan: 2024, Ipk: 3.5},
			harusValid: false,
		},
		{
			nama:       "NIM diawali huruf selain H",
			data:       contohMahasiswa{Nim: "A1A024001", Email: "aziz@unsoed.ac.id", Angkatan: 2024, Ipk: 3.5},
			harusValid: false,
		},
		{
			nama:       "Email dan IPK tidak valid",
			data:       contohMahasiswa{Nim: "H1H024050", Email: "salah", Angkatan: 1995, Ipk: 4.5},
			harusValid: false,
		},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			galat := validasi.Periksa(k.data)
			if k.harusValid && galat != nil {
				t.Fatalf("diharapkan valid, tetapi memperoleh galat: %+v", galat)
			}
			if !k.harusValid && len(galat) == 0 {
				t.Fatalf("diharapkan gagal validasi, tetapi tidak ada galat")
			}
		})
	}
}
