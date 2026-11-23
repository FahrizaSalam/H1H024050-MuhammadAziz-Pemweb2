# Laporan Praktikum Pemrograman Web II - Modul 9

**Nama** : Muhammad Aziz Ihza Fahriza Salam  
**NIM** : H1H024050  
**Matkul** : Praktikum Pemweb II  

---

## Praktikum Pemweb II

Pada Modul 9 ini, dilakukan integrasi antara aplikasi sisi klien (*frontend*) berbasis React (Vite) dengan dua implementasi backend yang telah dibangun pada modul-modul sebelumnya, yaitu **Laravel 13 (PHP)** hasil Modul 5 dan **Go Fiber v3** hasil Modul 8.

Integrasi mencakup konfigurasi *Cross-Origin Resource Sharing* (CORS) pada kedua sisi backend, pembuatan klien HTTP menggunakan Axios beserta request dan response interceptor, penanganan autentikasi berbasis token (*sessionStorage*), debounce pada pencarian data, paginasi, dan proteksi rute antarmuka.

---

## Tugas Praktikum

### 1. Tambahkan halaman formulir tambah mahasiswa lengkap dengan penampilan pesan galat validasi dari server.

Halaman formulir tambah mahasiswa dibuat pada komponen `src/halaman/TambahMahasiswa.jsx`. Halaman ini menyediakan antarmuka form interaktif untuk memasukkan atribut data mahasiswa, yaitu NIM, Nama Lengkap, Email, Program Studi (dropdown dinamis), Tahun Angkatan, IPK, dan Status Keaktifan Mahasiswa.

Ketika formulir dikirimkan (*submit*), data dikirim menggunakan metode `POST /api/mahasiswa`. Apabila data masukan melanggar aturan validasi di sisi server (misalnya NIM duplikat, format email salah, atau tahun angkatan di luar jangkauan), backend akan mengembalikan status HTTP `422 Unprocessable Entity`.

Lapisan adapter pada `src/api/abstraksiAdapter.js` menormalisasi struktur galat dari Laravel (`data.errors`) maupun Fiber (`data.galat`) ke dalam bentuk objek terstandarisasi `{ pesan: string, errors: { [field]: string } }`. Pesan galat kemudian ditampilkan pada dua tingkatan:
1. **Kotak Peringatan Global (*Top Alert Box*)**: Menampilkan ringkasan galat validasi di bagian atas formulir.
2. **Pesan Galat Tingkat Kolom (*Field-Level Error*)**: Border input yang bermasalah ditandai warna merah tegas dan pesan galat spesifik dimunculkan tepat di bawah bidang input terkait.

`src/halaman/TambahMahasiswa.jsx`

```jsx
import { useState, useEffect } from 'react'
import { useNavigate, Link } from 'react-router-dom'
import { simpanMahasiswa, ambilProgramStudi } from '../api/layananMahasiswa'
import { normalisasiGalatValidasi } from '../api/abstraksiAdapter'
import { ambilInfoBackendAktif } from '../api/konfigurasi'

export default function TambahMahasiswa() {
  const [nim, setNim] = useState('')
  const [nama, setNama] = useState('')
  const [email, setEmail] = useState('')
  const [programStudiId, setProgramStudiId] = useState('')
  const [angkatan, setAngkatan] = useState(new Date().getFullYear())
  const [ipk, setIpk] = useState('')
  const [aktif, setAktif] = useState(true)

  const [daftarProdi, setDaftarProdi] = useState([])
  const [pesanGalatUmum, setPesanGalatUmum] = useState('')
  const [galatField, setGalatField] = useState({})
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const [infoBackend, setInfoBackend] = useState(ambilInfoBackendAktif())

  const navigasi = useNavigate()

  useEffect(() => {
    async function muatProdi() {
      try {
        const prodi = await ambilProgramStudi()
        setDaftarProdi(prodi)
        if (prodi.length > 0) {
          setProgramStudiId(prodi[0].id || prodi[0].ID || 1)
        }
      } catch (err) {
        console.error('Gagal memuat prodi:', err)
      }
    }
    muatProdi()
  }, [])

  async function tanganiKirim(peristiwa) {
    peristiwa.preventDefault()
    setPesanGalatUmum('')
    setGalatField({})
    setSedangMemuat(true)

    const payload = {
      nim: nim.trim(),
      nama: nama.trim(),
      email: email.trim(),
      program_studi_id: Number(programStudiId),
      angkatan: Number(angkatan),
      ipk: ipk !== '' ? parseFloat(ipk) : 0,
      aktif: Boolean(aktif),
    }

    try {
      await simpanMahasiswa(payload)
      navigasi('/mahasiswa')
    } catch (galat) {
      // Normalisasi dan parsing respons galat validasi server (Tugas 1)
      const hasilNormalisasi = normalisasiGalatValidasi(galat)
      setPesanGalatUmum(hasilNormalisasi.pesan)
      setGalatField(hasilNormalisasi.errors)
    } finally {
      setSedangMemuat(false)
    }
  }

  return (
    <div style={styles.card}>
      <h1>Tambah Mahasiswa</h1>
      <p>Backend Tujuan: <strong>{infoBackend.label}</strong></p>

      {pesanGalatUmum && (
        <div style={styles.alertError}>
          <strong>Gagal Menyimpan Data:</strong> {pesanGalatUmum}
        </div>
      )}

      <form onSubmit={tanganiKirim}>
        {/* Input NIM dengan penampilan pesan galat validasi */}
        <div style={styles.formGroup}>
          <label htmlFor="nim">NIM *</label>
          <input
            id="nim"
            type="text"
            value={nim}
            onChange={(e) => setNim(e.target.value)}
            style={{
              ...styles.input,
              borderColor: galatField.nim ? '#dc2626' : '#cbd5e1',
            }}
            required
          />
          {galatField.nim && <span style={styles.errorText}>{galatField.nim}</span>}
        </div>

        {/* Input Email dengan validasi */}
        <div style={styles.formGroup}>
          <label htmlFor="email">Email *</label>
          <input
            id="email"
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            style={{
              ...styles.input,
              borderColor: galatField.email ? '#dc2626' : '#cbd5e1',
            }}
            required
          />
          {galatField.email && <span style={styles.errorText}>{galatField.email}</span>}
        </div>

        <button type="submit" disabled={sedangMemuat}>
          {sedangMemuat ? 'Menyimpan...' : 'Simpan Data Mahasiswa'}
        </button>
      </form>
    </div>
  )
}
```

Fungsi penormalisasi galat pada `src/api/abstraksiAdapter.js`:

```javascript
export function normalisasiGalatValidasi(galat) {
  const hasil = {
    pesan: 'Terjadi kesalahan saat validasi data',
    errors: {},
  }

  if (!galat || !galat.response) {
    hasil.pesan = galat?.message || 'Tidak dapat menghubungi server'
    return hasil
  }

  const status = galat.response.status
  const data = galat.response.data || {}
  hasil.pesan = data.pesan || data.message || `Galat HTTP ${status}`

  // Format validasi Laravel 422: data.errors = { nim: ['...'], email: ['...'] }
  if (data.errors && typeof data.errors === 'object') {
    for (const [kunci, pesanList] of Object.entries(data.errors)) {
      hasil.errors[kunci] = Array.isArray(pesanList) ? pesanList.join(', ') : String(pesanList)
    }
  }

  // Format validasi Fiber 422: data.galat = { nim: '...', email: '...' }
  if (data.galat && typeof data.galat === 'object') {
    for (const [kunci, pesan] of Object.entries(data.galat)) {
      hasil.errors[kunci] = String(pesan)
    }
  }

  return hasil
}
```

#### Pengujian Validasi Server:
Pengujian dilakukan dengan mengirim data yang melanggar aturan unik NIM dan format email ke endpoint `POST /api/mahasiswa`:

```bash
curl -X POST http://127.0.0.1:8000/api/mahasiswa \
  -H "Authorization: Bearer <token_admin>" \
  -H "Content-Type: application/json" \
  -H "Accept: application/json" \
  -d '{
    "program_studi_id": 1,
    "nim": "H1H024050",
    "nama": "Muhammad Aziz",
    "email": "bukan-format-email",
    "angkatan": 1990,
    "ipk": 3.80
  }'
```

Hasil respons galat HTTP 422 dari server:

```json
{
  "message": "The given data was invalid.",
  "errors": {
    "nim": [
      "NIM tersebut sudah terdaftar"
    ],
    "email": [
      "Format email tidak valid"
    ],
    "angkatan": [
      "Tahun angkatan tidak wajar"
    ]
  }
}
```

Antarmuka formulir secara langsung menangkap respons tersebut dan merender border input merah serta keterangan teks galat di bawah masing-masing kolom input yang bersangkutan, memenuhi seluruh ketentuan Tugas 1.

---

### 2. Tambahkan tombol hapus dengan dialog konfirmasi serta pembaruan daftar setelah penghapusan berhasil.

Fitur hapus data mahasiswa ditambahkan pada tabel komponen `src/halaman/DaftarMahasiswa.jsx` dalam kolom khusus **Aksi**. Setiap baris data memiliki tombol **Hapus**.

Alur eksekusi fitur hapus:
1. Pengguna mengklik tombol **Hapus**.
2. Sistem memunculkan dialog konfirmasi bawaan peramban (`window.confirm`) yang menyertakan informasi identitas spesifik mahasiswa (Nama dan NIM) agar mencegah ketidaksengajaan penghapusan data.
3. Apabila pengguna menekan *Batal* (*Cancel*), eksekusi dihentikan.
4. Apabila dikonfirmasi (*OK*), tombol menampilkan status indikator `Menghapus...` dan mengirimkan permintaan HTTP `DELETE /api/mahasiswa/{id}` dengan otorisasi Bearer Token admin.
5. Setelah server merespons sukses (HTTP 200), banner notifikasi hijau dimunculkan dan fungsi `muatData(halaman, cari)` dipanggil ulang secara otomatis tanpa me-reload peramban secara keseluruhan (*SPA reactive update*).

`src/halaman/DaftarMahasiswa.jsx`

```jsx
// Penanganan Hapus Mahasiswa dengan Konfirmasi (Tugas Praktikum 2)
async function tanganiHapus(mahasiswa) {
  const konfirmasi = window.confirm(
    `Apakah Anda yakin ingin menghapus mahasiswa:\nNama: ${mahasiswa.nama}\nNIM: ${mahasiswa.nim}?`
  )

  if (!konfirmasi) return

  setIdSedangDihapus(mahasiswa.id)
  setPesanGalat('')
  setPesanSukses('')

  try {
    await hapusMahasiswa(mahasiswa.id)
    setPesanSukses(`Mahasiswa "${mahasiswa.nama}" (${mahasiswa.nim}) berhasil dihapus.`)
    // Pembaruan daftar data secara otomatis tanpa reload halaman
    await muatData(halaman, cari)
  } catch (galat) {
    const pesan =
      galat.response?.data?.pesan ||
      galat.response?.data?.message ||
      'Gagal menghapus data mahasiswa (pastikan peran Anda adalah admin)'
    setPesanGalat(pesan)
  } finally {
    setIdSedangDihapus(null)
  }
}
```

Penyematan tombol pada baris tabel:

```jsx
<td style={styles.tdAksi}>
  <button
    onClick={() => tanganiHapus(mahasiswa)}
    disabled={idSedangDihapus === mahasiswa.id}
    style={styles.hapusBtn}
    title="Hapus data mahasiswa"
  >
    {idSedangDihapus === mahasiswa.id ? 'Menghapus...' : 'Hapus'}
  </button>
</td>
```

#### Pengujian Fitur Hapus:
Permintaan HTTP penghapusan mahasiswa menggunakan token admin:

```bash
curl -X DELETE http://127.0.0.1:8000/api/mahasiswa/1 \
  -H "Authorization: Bearer <token_admin>" \
  -H "Accept: application/json"
```

Hasil respons sukses dari server:

```json
{
  "sukses": true,
  "pesan": "Data mahasiswa berhasil dihapus"
}
```

Setelah respons diterima, baris data dengan ID 1 langsung hilang dari tabel antarmuka React dan pesan konfirmasi sukses berwarna hijau ditampilkan kepada pengguna.

---

### 3. Buat lapisan abstraksi sederhana agar aplikasi frontend dapat berpindah antara backend Laravel dan Fiber melalui satu pengaturan.

Tantangan utama dalam mengonsumsi dua backend berbeda adalah adanya **disparitas kontrak API** antara Laravel (PHP) dan Fiber (Go):
- **Payload Login:** Laravel menuntut properti `password`, sedangkan Fiber menuntut properti `kata_sandi`.
- **Parameter Kueri Paginasi:** Laravel menggunakan kueri `page`, sedangkan Fiber menggunakan kueri `halaman`.
- **Struktur Metadata Paginasi:** Laravel mengembalikan `{ meta: { current_page, last_page, per_page, total } }`, sedangkan Fiber mengembalikan `{ meta: { halaman, total_halaman, per_halaman, total } }`.
- **Header Tambahan:** Fiber memanfaatkan middleware `KunciApi` yang memerlukan header `X-Api-Key: kuncirahasia2026`.
- **Format Token:** Laravel menerbitkan Sanctum Opaque Token (`id|hash...`), sedangkan Fiber menerbitkan JSON Web Token (JWT).

Untuk menyelesaikan persoalan ini secara elegan tanpa mengotori komponen antarmuka (*UI decoupling*), dibangun **Lapisan Abstraksi Adaptor** (*Adapter Pattern*) yang terdiri dari:

#### 1. Berkas Konfigurasi Titik Tunggal (`src/api/konfigurasi.js`)
Menyimpan konfigurasi terpusat dan memfasilitasi pergantian backend baik melalui `localStorage`, environment variable (`.env`), maupun elemen dropdown interaktif pada `Navbar.jsx`:

```javascript
export const BACKEND_LARAVEL = 'laravel'
export const BACKEND_FIBER = 'fiber'

export const DAFTAR_BACKEND = {
  [BACKEND_LARAVEL]: {
    id: BACKEND_LARAVEL,
    label: 'Laravel 13 (PHP)',
    baseURL: import.meta.env.VITE_API_LARAVEL || 'http://127.0.0.1:8000/api',
    authPayloadField: 'password',
    paginationPageField: 'page',
    kunciApiDiperlukan: false,
  },
  [BACKEND_FIBER]: {
    id: BACKEND_FIBER,
    label: 'Fiber v3 (Go)',
    baseURL: import.meta.env.VITE_API_FIBER || 'http://localhost:3000/api',
    authPayloadField: 'kata_sandi',
    paginationPageField: 'halaman',
    kunciApiDiperlukan: true,
  },
}

const KUNCI_STORAGE = 'pemweb2_backend_aktif'

export function ambilBackendAktif() {
  const tersimpan = localStorage.getItem(KUNCI_STORAGE)
  if (tersimpan && DAFTAR_BACKEND[tersimpan]) {
    return tersimpan
  }
  return import.meta.env.VITE_DEFAULT_BACKEND || BACKEND_LARAVEL
}

export function setBackendAktif(namaBackend) {
  if (DAFTAR_BACKEND[namaBackend]) {
    localStorage.setItem(KUNCI_STORAGE, namaBackend)
    window.dispatchEvent(new CustomEvent('backend-changed', { detail: namaBackend }))
    return true
  }
  return false
}

export function ambilBaseURL() {
  return DAFTAR_BACKEND[ambilBackendAktif()].baseURL
}
```

#### 2. Klien Axios Dinamis (`src/api/klien.js`)
Request interceptor menyuntikkan `baseURL` dinamis sesuai backend aktif, menyertakan token Bearer, serta menyisipkan header `X-Api-Key` secara otomatis jika targetnya adalah Fiber:

```javascript
klien.interceptors.request.use((konfigurasi) => {
  konfigurasi.baseURL = ambilBaseURL()
  const token = sessionStorage.getItem('token')
  if (token) {
    konfigurasi.headers.Authorization = `Bearer ${token}`
  }
  const infoBackend = DAFTAR_BACKEND[ambilBackendAktif()]
  if (infoBackend.kunciApiDiperlukan) {
    konfigurasi.headers['X-Api-Key'] = 'kuncirahasia2026'
  }
  return konfigurasi
})
```

#### 3. Modul Adaptor Penerjemah Kontrak (`src/api/abstraksiAdapter.js`)
Menerjemahkan parameter dan menormalisasi respons:

```javascript
// Transformasi payload login
export function sesuaikanPayloadLogin(email, kataSandi) {
  const backend = ambilBackendAktif()
  return backend === BACKEND_FIBER
    ? { email, kata_sandi: kataSandi }
    : { email, password: kataSandi }
}

// Transformasi parameter kueri list
export function sesuaikanParamDaftar(param = {}) {
  const backend = ambilBackendAktif()
  const { page = 1, per_halaman = 10, cari = '' } = param
  return backend === BACKEND_FIBER
    ? { halaman: page, per_halaman, cari }
    : { page, per_halaman, cari }
}

// Normalisasi respons data dan metadata paginasi
export function normalisasiDaftarMahasiswa(responsData) {
  const backend = ambilBackendAktif()
  const items = Array.isArray(responsData.data) ? responsData.data : []

  const metaNormal = backend === BACKEND_FIBER
    ? {
        current_page: responsData.meta?.halaman || 1,
        last_page: responsData.meta?.total_halaman || 1,
        per_page: responsData.meta?.per_halaman || 10,
        total: responsData.meta?.total || items.length,
      }
    : {
        current_page: responsData.meta?.current_page || 1,
        last_page: responsData.meta?.last_page || 1,
        per_page: responsData.meta?.per_page || 10,
        total: responsData.meta?.total || items.length,
      }

  return { data: items, meta: metaNormal }
}
```

Dengan desain ini, seluruh komponen antarmuka pengguna (`Login`, `DaftarMahasiswa`, `TambahMahasiswa`) dapat beroperasi secara konsisten tanpa perlu mengetahui backend mana yang sedang melayani permintaan.

---

### 4. Buat tabel perbandingan struktur respons kedua backend beserta usulan kontrak API tunggal yang dapat dipakai keduanya.

#### A. Tabel Perbandingan Struktur Respons Backend

| Operasi API | Backend Laravel 13 (Modul 5) | Backend Fiber v3 (Modul 8) | Analisis Disparitas |
|---|---|---|---|
| **Autentikasi Login (`POST /auth/login`)** | <pre>{<br>  "sukses": true,<br>  "pesan": "Login berhasil",<br>  "data": {<br>    "pengguna": {<br>      "id": 1,<br>      "nama": "Administrator",<br>      "email": "admin@unsoed.ac.id",<br>      "peran": "admin"<br>    },<br>    "token": "1\|abc..."<br>  }<br>}</pre> | <pre>{<br>  "sukses": true,<br>  "pesan": "Login berhasil",<br>  "data": {<br>    "pengguna": {<br>      "ID": 1,<br>      "nama": "Administrator",<br>      "email": "admin@unsoed.ac.id",<br>      "peran": "admin"<br>    },<br>    "token": "eyJhbGci...",<br>    "tipe": "Bearer"<br>  }<br>}</pre> | 1. Field input login: `password` (Laravel) vs `kata_sandi` (Fiber).<br>2. Properti objek pengguna: Laravel huruf kecil (`id`), Fiber PascalCase (`ID`, `CreatedAt`).<br>3. Fiber menyertakan atribut `"tipe": "Bearer"`. |
| **Daftar Mahasiswa (`GET /mahasiswa`)** | <pre>{<br>  "data": [<br>    {<br>      "id": 1,<br>      "nim": "H1H024050",<br>      "nama": "Aziz",<br>      "angkatan": 2024,<br>      "ipk": 3.85<br>    }<br>  ],<br>  "meta": {<br>    "current_page": 1,<br>    "last_page": 4,<br>    "per_page": 10,<br>    "total": 35<br>  }<br>}</pre> | <pre>{<br>  "sukses": true,<br>  "data": [<br>    {<br>      "id": 1,<br>      "nim": "H1H024050",<br>      "nama": "Aziz",<br>      "angkatan": 2024,<br>      "ipk": 3.85<br>    }<br>  ],<br>  "meta": {<br>    "halaman": 1,<br>    "total_halaman": 4,<br>    "per_halaman": 10,<br>    "total": 35<br>  }<br>}</pre> | 1. Parameter kueri: `page` (Laravel) vs `halaman` (Fiber).<br>2. Metadata paginasi: Laravel memakai `current_page` dan `last_page`, Fiber memakai `halaman` dan `total_halaman`.<br>3. Laravel membungkus langsung dalam JsonResource tanpa atribut `sukses: true` di root. |
| **Tambah Mahasiswa (`POST /mahasiswa`) Sukses (201)** | <pre>{<br>  "sukses": true,<br>  "pesan": "Data mahasiswa berhasil dibuat",<br>  "data": { "id": 36, ... }<br>}</pre> | <pre>{<br>  "sukses": true,<br>  "pesan": "Data mahasiswa berhasil dibuat",<br>  "data": { "id": 36, ... }<br>}</pre> | Struktur respons sukses pada saat create sudah setara dan seragam. |
| **Galat Validasi (`POST /mahasiswa`) (422)** | <pre>{<br>  "message": "The given data was invalid.",<br>  "errors": {<br>    "nim": ["NIM tersebut sudah terdaftar"],<br>    "email": ["Format email tidak valid"]<br>  }<br>}</pre> | <pre>{<br>  "sukses": false,<br>  "pesan": "Data yang dikirim tidak valid",<br>  "galat": {<br>    "nim": "nim wajib diisi",<br>    "email": "format email tidak valid"<br>  }<br>}</pre> | 1. Kunci pesan utama: `message` (Laravel) vs `pesan` (Fiber).<br>2. Kamus pesan galat: Laravel memakai `errors` dengan nilai array string, Fiber memakai `galat` dengan nilai string tunggal. |
| **Hapus Mahasiswa (`DELETE /mahasiswa/{id}`) (200)** | <pre>{<br>  "sukses": true,<br>  "pesan": "Data mahasiswa berhasil dihapus"<br>}</pre> | <pre>{<br>  "sukses": true,<br>  "pesan": "Data mahasiswa berhasil dihapus"<br>}</pre> | Struktur respons penghapusan identik pada kedua framework. |

---

#### B. Usulan Kontrak API Tunggal (Unified RESTful API Specification)

Agar kedua backend dapat beroperasi di bawah kontrak yang seragam tanpa memerlukan lapisan adaptor rumit di sisi frontend, diusulkan standar kontrak berbasis **JSend-Extended Envelope Pattern**:

##### 1. Standar Format Respons Sukses Umum
```json
{
  "sukses": true,
  "pesan": "Operasi berhasil dijalankan",
  "data": {},
  "meta": null
}
```

##### 2. Standar Respons Koleksi & Paginasi (`GET /api/mahasiswa`)
Parameter kueri disepakati: `page`, `per_page`, `cari`, `angkatan`.
```json
{
  "sukses": true,
  "pesan": "Daftar data mahasiswa berhasil dimuat",
  "data": [
    {
      "id": 1,
      "nim": "H1H024050",
      "nama": "Muhammad Aziz",
      "email": "aziz@unsoed.ac.id",
      "angkatan": 2024,
      "ipk": 3.85,
      "aktif": true,
      "program_studi_id": 1,
      "program_studi": {
        "id": 1,
        "kode": "TK",
        "nama": "Teknik Komputer"
      }
    }
  ],
  "meta": {
    "current_page": 1,
    "last_page": 4,
    "per_page": 10,
    "total": 35
  }
}
```

##### 3. Standar Permintaan dan Respons Login (`POST /api/auth/login`)
- Payload Permintaan (*Request Body*):
```json
{
  "email": "admin@unsoed.ac.id",
  "kata_sandi": "rahasia1234"
}
```
- Format Respons:
```json
{
  "sukses": true,
  "pesan": "Login berhasil",
  "data": {
    "token": "token_string_here",
    "tipe": "Bearer",
    "pengguna": {
      "id": 1,
      "nama": "Administrator",
      "email": "admin@unsoed.ac.id",
      "peran": "admin"
    }
  }
}
```

##### 4. Standar Format Respons Galat Validasi (HTTP 422)
```json
{
  "sukses": false,
  "pesan": "Data yang dikirim tidak valid",
  "galat": {
    "nim": ["NIM tersebut sudah terdaftar"],
    "email": ["Format email tidak valid"]
  }
}
```

---

## Pertanyaan Pembahasan

### 1. Mengapa galat CORS tidak dapat diselesaikan dari sisi frontend?

Galat *Cross-Origin Resource Sharing* (CORS) adalah mekanisme keamanan yang diimplementasikan dan ditegakkan secara ketat oleh mesin peramban web (*browser engine*), berdasarkan kebijakan *Same-Origin Policy* (SOP). 

Alasan mendasar mengapa galat CORS tidak dapat diselesaikan dari kode frontend adalah:

1. **Origin Ditentukan oleh Lingkungan Eksekusi**: *Origin* dibentuk oleh skema protokol, nama domain (host), dan nomor port (misalnya `http://localhost:5173`). Ketika JavaScript di frontend mengirimkan permintaan AJAX atau Fetch ke origin yang berbeda (misalnya `http://localhost:8000`), peramban mendeteksi perbedaan origin tersebut secara otomatis.
2. **Kewenangan Pemberian Izin Berada pada Server**: Mekanisme CORS dirancang untuk melindungi sumber daya server dari akses tidak sah oleh situs web pihak ketiga yang dibuka di peramban pengguna. Oleh karena itu, peramban mengharuskan server menyatakan izinnya secara eksplisit melalui header respons HTTP seperti `Access-Control-Allow-Origin`, `Access-Control-Allow-Methods`, dan `Access-Control-Allow-Headers`.
3. **Mekanisme Permintaan Preflight (OPTIONS)**: Untuk permintaan non-sederhana (seperti permintaan yang menyertakan header `Authorization`, `Content-Type: application/json`, atau metode `PUT`/`DELETE`), peramban terlebih dahulu mengirimkan permintaan `OPTIONS` (*preflight request*) ke server. Apabila server tidak menjawab permintaan preflight ini dengan header CORS yang tepat, peramban akan langsung membatalkan pengiriman permintaan utama dan menolak respons tanpa mengizinkan kode JavaScript membacanya.
4. **Isolasi Lingkungan Sandbox Peramban**: JavaScript yang berjalan di peramban berada dalam lingkungan *sandbox* dengan batasan keamanan yang sangat ketat. Kode JavaScript klien tidak memiliki hak akses sistem maupun wewenang untuk memalsukan origin permintaan atau memaksa peramban mengabaikan header respons server. 

Upaya mematikan CORS melalui ekstensi browser hanya menonaktifkan pemeriksaan pada browser lokal pengembang secara artifisial, namun aplikasi akan langsung gagal berfungsi ketika diakses oleh pengguna riil di peramban standar. Oleh sebab itu, satu-satunya cara yang valid dan permanen untuk menyelesaikan galat CORS adalah mengonfigurasi middleware CORS pada sisi server backend.

---

### 2. Jelaskan kelebihan dan kekurangan penyimpanan token pada `sessionStorage` dibandingkan cookie `HttpOnly`.

Pilihan lokasi penyimpanan token otentikasi di sisi klien melibatkan *trade-off* mendalam antara keamanan, cakupan sesi, dan kompleksitas arsitektur:

| Kriteria Analisis | Penyimpanan pada `sessionStorage` | Penyimpanan pada Cookie `HttpOnly` |
|---|---|---|
| **Ketahanan terhadap Serangan XSS (Cross-Site Scripting)** | **Rentan.** Seluruh objek penyimpanan web (`sessionStorage` dan `localStorage`) dapat diakses langsung oleh skrip JavaScript apa pun yang dieksekusi pada origin yang sama via `sessionStorage.getItem('token')`. Apabila aplikasi memiliki celah XSS, penyerang dapat mengekstrak token dan membajak akun. | **Sangat Aman.** Cookie dengan atribut `HttpOnly` diblokir total dari API JavaScript (`document.cookie`). Bahkan jika penyerang berhasil menyuntikkan skrip berbahaya melalui XSS, penyerang tidak dapat membaca nilai token secara langsung. |
| **Ketahanan terhadap Serangan CSRF (Cross-Site Request Forgery)** | **Sangat Aman secara Alami.** Peramban tidak akan pernah menyertakan nilai `sessionStorage` secara otomatis pada permintaan lintas situs. Token harus disuntikkan secara eksplisit melalui kode JavaScript (misalnya pada header `Authorization: Bearer`), sehingga penyerang lintas domain tidak dapat memicu aksi berbahaya tanpa keterlibatan skrip aplikasi. | **Rentan jika tanpa proteksi tambahan.** Peramban secara otomatis melampirkan cookie pada setiap permintaan HTTP ke domain penerbit, bahkan saat permintaan diinisiasi dari domain luar. Memerlukan penerapan atribut `SameSite=Strict/Lax` atau mekanisme Anti-CSRF token tambahan. |
| **Siklus Hidup (*Lifecycle*) dan Cakupan Sesi** | **Terisolasi per-tab.** Sesi token hanya hidup selama tab peramban aktif. Menutup tab akan menghapus token seketika. Membuka tab baru (meskipun pada URL yang sama) mengharuskan pengguna login kembali. | **Persisten dan Multi-Tab.** Mengikuti pengaturan atribut `Max-Age` atau `Expires`. Berlaku dan dapat digunakan secara bersamaan di seluruh tab dan jendela peramban pada domain terkait. |
| **Kemudahan Integrasi REST API Lintas Domain** | **Sangat Mudah dan Fleksibel.** Sangat cocok untuk arsitektur Single Page Application (SPA) dan microservice yang memisahkan domain/port frontend dan backend. Tidak terikat aturan rumit manajemen cookie lintas origin. | **Memerlukan Konfigurasi Ekstra.** Memerlukan aktivasi header `Access-Control-Allow-Credentials: true` pada CORS backend dan penentuan origin eksplisit (tidak boleh menggunakan wildcard `*`), serta sinkronisasi domain cookie. |

---

### 3. Apa fungsi interceptor pada Axios dan masalah apa yang dicegah olehnya?

Interceptor pada Axios berfungsi sebagai perantara (*middleware pipeline*) di sisi klien HTTP yang dapat mencegat dan memanipulasi permintaan (*request interceptor*) sebelum dikirimkan ke jaringan, maupun mencegat dan mengolah respons (*response interceptor*) sebelum diteruskan ke blok `then` atau `catch` komponen pemanggil.

#### Masalah-masalah yang Dicegah oleh Interceptor:

1. **Pencegahan Pelanggaran Prinsip DRY (*Don't Repeat Yourself*):**
   - *Masalah:* Tanpa request interceptor, setiap fungsi yang memanggil API terproteksi harus menuliskan kode pengambilan token dari *storage* dan mendefinisikan header `Authorization: Bearer ${token}` secara manual dan berulang di puluhan file komponen.
   - *Solusi:* Request interceptor menyuntikkan header otorisasi secara otomatis pada semua permintaan HTTP yang keluar dari satu titik konfigurasi terpusat.

2. **Pencegahan Status Sesi Tidak Sinkron (*Zombie Session*) pada Galat 401 Unauthorized:**
   - *Masalah:* Jika token otentikasi kedaluwarsa atau dicabut di server saat pengguna sedang aktif menggunakan antarmuka, permintaan API akan menghasilkan galat `401 Unauthorized`. Tanpa response interceptor, penanganan galat 401 harus di-copy-paste di setiap blok `catch` pada setiap halaman. Kelalaian sedikit saja membuat antarmuka tetap menampilkan state login meskipun sesi di server telah mati.
   - *Solusi:* Response interceptor secara terpusat menangkap status HTTP 401, otomatis menghapus token kedaluwarsa dari `sessionStorage`, dan mengarahkan pengguna secara seketika ke rute login (`/login`).

3. **Pencegahan Redundansi Penanganan Token Refresh:**
   - Interceptor memungkinkan implementasi *silent refresh*, yaitu menyegarkan token secara otomatis di belakang layar ketika mendeteksi masa berlaku token hampir habis, tanpa disadari oleh pengguna dan tanpa menginterupsi alur kerja aplikasi.

4. **Penyatuan Format Penanganan Galat Jaringan (*Centralized Error Formatting*):**
   - Menjembatani berbagai jenis galat jaringan (koneksi terputus, timeout, server offline) menjadi format galat terpadu yang dapat dipahami secara seragam oleh seluruh komponen aplikasi.

---

### 4. Mengapa penanganan status memuat (*loading state*) dan galat (*error state*) penting bagi pengalaman pengguna (*user experience*)?

Aplikasi berbasis web modern bersifat *asynchronous*. Antara saat pengguna memicu suatu tindakan (seperti mengklik tombol login atau mencari data) hingga server memberikan respons, terdapat jeda waktu latensi jaringan dan komputasi database. Penanganan status memuat dan galat sangat krusial karena alasan-alasan berikut:

1. **Kepastian Status Sistem (*Visibility of System Status*):**
   Sesuai prinsip nomor satu dalam *10 Usability Heuristics for User Interface Design* oleh Jakob Nielsen, sistem harus selalu menginformasikan status operasinya kepada pengguna melalui umpan balik yang relevan dalam waktu yang wajar. Tampilan indikator memuat (seperti tulisan `Memuat data...`, animasi spinner, atau teks tombol berubah menjadi `Menyimpan...`) memberikan kepastian visual bahwa input pengguna telah diterima dan saat ini sedang diproses oleh sistem.

2. **Pencegahan Masalah Operasional dan *Double Submission*:**
   Tanpa adanya status memuat yang menonaktifkan tombol secara visual (*disabled state*), pengguna yang merasa tidak ada respons dari sistem cenderung mengklik tombol submit berulang kali. Hal ini dapat menimbulkan dampak buruk seperti terkirimnya data ganda ke basis data (*duplicate record*), kebingungan alur pembayaran, atau beban kerja server yang tidak perlu.

3. **Menghilangkan Kecemasan Layar Kosong (*Blank Screen Anxiety*):**
   Jika data tabel sedang diambil namun tidak ada indikator pemuatan, pengguna akan melihat layar kosong dan mengira aplikasi mengalami kegagalan, *crash*, atau membeku (*freeze*), yang menurunkan kepercayaan pengguna terhadap keandalan sistem.

4. **Pemberitahuan Galat yang Memandu dan Dapat Ditindaklanjuti (*Actionable Error Guidance*):**
   Ketika operasi gagal (misalnya NIM duplikat atau koneksi terputus), menyajikan pesan galat yang jelas, spesifik, dan manusiawi sangat penting. Pengguna tidak boleh dibiarkan bingung oleh kegagalan tanpa pesan atau dihadapkan pada kode galat teknis yang tidak dimengerti. Pesan galat yang baik memberi tahu pengguna secara tepat apa yang salah dan langkah perbaikan apa yang dapat dilakukan (misalnya mengganti email atau memeriksa format input), sehingga meminimalkan frustrasi pengguna.
