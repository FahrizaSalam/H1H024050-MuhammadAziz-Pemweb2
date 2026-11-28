package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/handler"
)

func TestStatusEndpoint(t *testing.T) {
	app := fiber.New()

	app.Get("/api/status", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"sukses": true})
	})

	permintaan := httptest.NewRequest("GET", "/api/status", nil)

	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}

	if respons.StatusCode != 200 {
		t.Errorf("status yang diharapkan 200, diperoleh %d", respons.StatusCode)
	}
}

func TestDetailMahasiswaIdBukanAngka(t *testing.T) {
	app := fiber.New()

	app.Get("/api/mahasiswa/:id", handler.DetailMahasiswa)

	permintaan := httptest.NewRequest("GET", "/api/mahasiswa/abc", nil)

	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}

	if respons.StatusCode != 400 {
		t.Errorf("status yang diharapkan 400, diperoleh %d", respons.StatusCode)
	}
}

func TestBuatMahasiswaBodyTidakValid(t *testing.T) {
	app := fiber.New()
	app.Post("/api/mahasiswa", handler.BuatMahasiswa)

	permintaan := httptest.NewRequest("POST", "/api/mahasiswa", bytes.NewBufferString("{bukan-json"))
	permintaan.Header.Set("Content-Type", "application/json")

	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}

	if respons.StatusCode != 400 {
		t.Errorf("status yang diharapkan 400, diperoleh %d", respons.StatusCode)
	}
}

func TestBuatMahasiswaValidasiGagal(t *testing.T) {
	app := fiber.New()
	app.Post("/api/mahasiswa", handler.BuatMahasiswa)

	body := `{"program_studi_id":1,"nim":"12345","nama":"Ab","email":"salah","angkatan":1990,"ipk":5.0}`
	permintaan := httptest.NewRequest("POST", "/api/mahasiswa", bytes.NewBufferString(body))
	permintaan.Header.Set("Content-Type", "application/json")

	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}

	if respons.StatusCode != 422 {
		t.Errorf("status yang diharapkan 422, diperoleh %d", respons.StatusCode)
	}

	var hasil map[string]any
	if err := json.NewDecoder(respons.Body).Decode(&hasil); err != nil {
		t.Fatal(err)
	}

	if hasil["sukses"] != false {
		t.Errorf("diharapkan sukses bernilai false, diperoleh %v", hasil["sukses"])
	}
}

func TestPerbaruiHapusPulihkanIdBukanAngka(t *testing.T) {
	app := fiber.New()
	app.Put("/api/mahasiswa/:id", handler.PerbaruiMahasiswa)
	app.Delete("/api/mahasiswa/:id", handler.HapusMahasiswa)
	app.Post("/api/mahasiswa/:id/pulihkan", handler.PulihkanMahasiswa)

	kasus := []struct {
		metode string
		url    string
	}{
		{"PUT", "/api/mahasiswa/abc"},
		{"DELETE", "/api/mahasiswa/abc"},
		{"POST", "/api/mahasiswa/abc/pulihkan"},
	}

	for _, k := range kasus {
		permintaan := httptest.NewRequest(k.metode, k.url, nil)
		respons, err := app.Test(permintaan)
		if err != nil {
			t.Fatal(err)
		}
		if respons.StatusCode != 400 {
			t.Errorf("%s %s: status diharapkan 400, diperoleh %d", k.metode, k.url, respons.StatusCode)
		}
	}
}

func TestLoginDanRegistrasiValidasiGagal(t *testing.T) {
	app := fiber.New()
	app.Post("/api/auth/login", handler.Login)
	app.Post("/api/auth/registrasi", handler.Registrasi)

	kasus := []struct {
		url  string
		body string
	}{
		{"/api/auth/login", `{"email":"bukan-email","kata_sandi":""}`},
		{"/api/auth/registrasi", `{"nama":"Ab","email":"bukan-email","kata_sandi":"123"}`},
	}

	for _, k := range kasus {
		permintaan := httptest.NewRequest("POST", k.url, bytes.NewBufferString(k.body))
		permintaan.Header.Set("Content-Type", "application/json")

		respons, err := app.Test(permintaan)
		if err != nil {
			t.Fatal(err)
		}

		if respons.StatusCode != 422 {
			t.Errorf("POST %s: status diharapkan 422, diperoleh %d", k.url, respons.StatusCode)
		}
	}
}

func TestMatakuliahIdBukanAngkaDanValidasi(t *testing.T) {
	app := fiber.New()
	app.Get("/api/matakuliah/:id", handler.DetailMatakuliah)
	app.Post("/api/matakuliah", handler.BuatMatakuliah)
	app.Put("/api/matakuliah/:id", handler.PerbaruiMatakuliah)
	app.Delete("/api/matakuliah/:id", handler.HapusMatakuliah)

	for _, metode := range []string{"GET", "PUT", "DELETE"} {
		permintaan := httptest.NewRequest(metode, "/api/matakuliah/abc", nil)
		respons, err := app.Test(permintaan)
		if err != nil {
			t.Fatal(err)
		}
		if respons.StatusCode != 400 {
			t.Errorf("%s /api/matakuliah/abc: status diharapkan 400, diperoleh %d", metode, respons.StatusCode)
		}
	}

	reqValidasi := httptest.NewRequest("POST", "/api/matakuliah", bytes.NewBufferString(`{"kode":"A","sks":9}`))
	reqValidasi.Header.Set("Content-Type", "application/json")
	respValidasi, err := app.Test(reqValidasi)
	if err != nil {
		t.Fatal(err)
	}
	if respValidasi.StatusCode != 422 {
		t.Errorf("POST /api/matakuliah tidak valid diharapkan 422, diperoleh %d", respValidasi.StatusCode)
	}
}
