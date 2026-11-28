package router_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/router"
)

func TestRuteTerlindungiDanStatus(t *testing.T) {
	app := fiber.New()
	router.Daftarkan(app)

	respStatus, err := app.Test(httptest.NewRequest("GET", "/api/status", nil))
	if err != nil {
		t.Fatal(err)
	}
	if respStatus.StatusCode != 200 {
		t.Errorf("GET /api/status diharapkan 200, diperoleh %d", respStatus.StatusCode)
	}

	ruteTerlindungi := []struct {
		metode string
		path   string
	}{
		{"GET", "/api/auth/profil"},
		{"GET", "/api/mahasiswa"},
		{"POST", "/api/mahasiswa"},
		{"POST", "/api/matakuliah"},
		{"PUT", "/api/matakuliah/1"},
		{"DELETE", "/api/matakuliah/1"},
	}

	for _, r := range ruteTerlindungi {
		resp, err := app.Test(httptest.NewRequest(r.metode, r.path, nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 401 {
			t.Errorf("%s %s tanpa token diharapkan 401, diperoleh %d", r.metode, r.path, resp.StatusCode)
		}
	}
}
