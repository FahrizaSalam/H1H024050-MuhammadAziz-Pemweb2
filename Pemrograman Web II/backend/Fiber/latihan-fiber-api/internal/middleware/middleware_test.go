package middleware_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/middleware"
)

func TestKunciApiMiddleware(t *testing.T) {
	app := fiber.New()
	app.Use(middleware.KunciApi("kunci-rahasia"))
	app.Get("/uji", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	respTanpaKunci, err := app.Test(httptest.NewRequest("GET", "/uji", nil))
	if err != nil {
		t.Fatal(err)
	}
	if respTanpaKunci.StatusCode != 401 {
		t.Errorf("tanpa header X-Api-Key diharapkan 401, diperoleh %d", respTanpaKunci.StatusCode)
	}

	reqSalah := httptest.NewRequest("GET", "/uji", nil)
	reqSalah.Header.Set("X-Api-Key", "salah")
	respSalah, err := app.Test(reqSalah)
	if err != nil {
		t.Fatal(err)
	}
	if respSalah.StatusCode != 401 {
		t.Errorf("kunci salah diharapkan 401, diperoleh %d", respSalah.StatusCode)
	}

	reqBenar := httptest.NewRequest("GET", "/uji", nil)
	reqBenar.Header.Set("X-Api-Key", "kunci-rahasia")
	respBenar, err := app.Test(reqBenar)
	if err != nil {
		t.Fatal(err)
	}
	if respBenar.StatusCode != 200 {
		t.Errorf("kunci benar diharapkan 200, diperoleh %d", respBenar.StatusCode)
	}
}

func TestAutentikasiDanHanyaPeranMiddleware(t *testing.T) {
	app := fiber.New()
	app.Get("/terlindungi", middleware.Autentikasi(), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
	app.Get("/khusus-admin", func(c fiber.Ctx) error {
		c.Locals("peran", c.Get("X-Test-Peran"))
		return c.Next()
	}, middleware.HanyaPeran("admin"), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	respTanpaAuth, _ := app.Test(httptest.NewRequest("GET", "/terlindungi", nil))
	if respTanpaAuth.StatusCode != 401 {
		t.Errorf("tanpa Authorization diharapkan 401, diperoleh %d", respTanpaAuth.StatusCode)
	}

	reqFormatSalah := httptest.NewRequest("GET", "/terlindungi", nil)
	reqFormatSalah.Header.Set("Authorization", "Token abc")
	respFormatSalah, _ := app.Test(reqFormatSalah)
	if respFormatSalah.StatusCode != 401 {
		t.Errorf("format Authorization salah diharapkan 401, diperoleh %d", respFormatSalah.StatusCode)
	}

	reqMhs := httptest.NewRequest("GET", "/khusus-admin", nil)
	reqMhs.Header.Set("X-Test-Peran", "mahasiswa")
	respMhs, _ := app.Test(reqMhs)
	if respMhs.StatusCode != 403 {
		t.Errorf("peran mahasiswa diharapkan 403, diperoleh %d", respMhs.StatusCode)
	}

	reqAdmin := httptest.NewRequest("GET", "/khusus-admin", nil)
	reqAdmin.Header.Set("X-Test-Peran", "admin")
	respAdmin, _ := app.Test(reqAdmin)
	if respAdmin.StatusCode != 200 {
		t.Errorf("peran admin diharapkan 200, diperoleh %d", respAdmin.StatusCode)
	}
}

func TestWaktuProsesMiddleware(t *testing.T) {
	app := fiber.New()
	app.Use(middleware.WaktuProses())
	app.Get("/waktu", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	resp, err := app.Test(httptest.NewRequest("GET", "/waktu", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.Header.Get("X-Waktu-Proses-Ms") == "" {
		t.Errorf("header X-Waktu-Proses-Ms seharusnya terisi")
	}
}
