<?php

namespace Tests\Feature;

use App\Models\Mahasiswa;
use App\Models\ProgramStudi;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\Hash;
use Laravel\Sanctum\Sanctum;
use Tests\TestCase;

class MahasiswaApiTest extends TestCase
{
    use RefreshDatabase;

    public function test_daftar_mahasiswa_menolak_permintaan_tanpa_token(): void
    {
        $respons = $this->getJson('/api/mahasiswa');

        $respons->assertStatus(401)
            ->assertJson([
                'sukses' => false,
            ]);
    }

    public function test_daftar_mahasiswa_mengembalikan_struktur_yang_benar(): void
    {
        $prodi = ProgramStudi::create([
            'kode' => 'TK',
            'nama' => 'Teknik Komputer',
            'jenjang' => 'S1',
        ]);

        Mahasiswa::create([
            'program_studi_id' => $prodi->id,
            'nim' => 'H1H024050',
            'nama' => 'Muhammad Aziz',
            'email' => 'aziz@example.com',
            'angkatan' => 2024,
            'ipk' => 3.85,
            'aktif' => true,
        ]);

        Sanctum::actingAs(User::factory()->create());

        $respons = $this->getJson('/api/mahasiswa');

        $respons->assertStatus(200)
            ->assertJsonStructure([
                'data' => [
                    '*' => ['id', 'nim', 'nama', 'angkatan', 'ipk'],
                ],
                'meta' => ['current_page', 'last_page', 'total'],
            ]);
    }

    public function test_membuat_mahasiswa_dengan_data_valid(): void
    {
        Sanctum::actingAs(
            User::factory()->create(['peran' => 'admin']),
            ['mahasiswa:tulis']
        );

        $prodi = ProgramStudi::create([
            'kode' => 'TK',
            'nama' => 'Teknik Komputer',
            'jenjang' => 'S1',
        ]);

        $respons = $this->postJson('/api/mahasiswa', [
            'program_studi_id' => $prodi->id,
            'nim' => 'H1A125010',
            'nama' => 'Gita Permata',
            'email' => 'gita@example.com',
            'angkatan' => 2025,
            'ipk' => 3.70,
        ]);

        $respons->assertStatus(201)
            ->assertJson([
                'sukses' => true,
            ]);

        $this->assertDatabaseHas('mahasiswas', ['nim' => 'H1A125010']);
    }

    public function test_membuat_mahasiswa_dengan_data_tidak_valid(): void
    {
        Sanctum::actingAs(
            User::factory()->create(['peran' => 'admin']),
            ['mahasiswa:tulis']
        );

        $respons = $this->postJson('/api/mahasiswa', [
            'nama' => 'Ab',
        ]);

        $respons->assertStatus(422)
            ->assertJson([
                'sukses' => false,
            ])
            ->assertJsonStructure([
                'sukses',
                'pesan',
                'galat' => ['program_studi_id', 'nim', 'email', 'angkatan'],
            ]);
    }

    public function test_membuat_mahasiswa_ditolak_tanpa_kemampuan_tulis(): void
    {
        Sanctum::actingAs(
            User::factory()->create(['peran' => 'mahasiswa']),
            ['mahasiswa:baca']
        );

        $respons = $this->postJson('/api/mahasiswa', [
            'program_studi_id' => 1,
            'nim' => 'H1A125099',
            'nama' => 'Tanpa Izin',
            'email' => 'tanpaizin@example.com',
            'angkatan' => 2025,
        ]);

        $respons->assertStatus(403);
    }

    public function test_menampilkan_detail_mahasiswa_dan_404_jika_tidak_ada(): void
    {
        $prodi = ProgramStudi::create([
            'kode' => 'IF',
            'nama' => 'Informatika',
            'jenjang' => 'S1',
        ]);

        $mahasiswa = Mahasiswa::create([
            'program_studi_id' => $prodi->id,
            'nim' => 'H1D024001',
            'nama' => 'Dewi Lestari',
            'email' => 'dewi@example.com',
            'angkatan' => 2024,
            'ipk' => 3.90,
            'aktif' => true,
        ]);

        Sanctum::actingAs(User::factory()->create());

        $this->getJson('/api/mahasiswa/' . $mahasiswa->id)
            ->assertStatus(200)
            ->assertJsonPath('data.nim', 'H1D024001');

        $this->getJson('/api/mahasiswa/99999')
            ->assertStatus(404)
            ->assertJson(['sukses' => false]);
    }

    public function test_memperbarui_mahasiswa_dengan_data_valid(): void
    {
        $prodi = ProgramStudi::create([
            'kode' => 'TK',
            'nama' => 'Teknik Komputer',
            'jenjang' => 'S1',
        ]);

        $mahasiswa = Mahasiswa::create([
            'program_studi_id' => $prodi->id,
            'nim' => 'H1H024099',
            'nama' => 'Rizky Pratama',
            'email' => 'rizky@example.com',
            'angkatan' => 2024,
            'ipk' => 3.20,
            'aktif' => true,
        ]);

        Sanctum::actingAs(
            User::factory()->create(['peran' => 'admin']),
            ['mahasiswa:tulis']
        );

        $respons = $this->putJson('/api/mahasiswa/' . $mahasiswa->id, [
            'ipk' => 3.75,
        ]);

        $respons->assertStatus(200)
            ->assertJsonPath('data.ipk', 3.75);

        $this->assertDatabaseHas('mahasiswas', [
            'id' => $mahasiswa->id,
            'ipk' => 3.75,
        ]);
    }

    public function test_menghapus_mahasiswa_hanya_diizinkan_untuk_admin(): void
    {
        $prodi = ProgramStudi::create([
            'kode' => 'TK',
            'nama' => 'Teknik Komputer',
            'jenjang' => 'S1',
        ]);

        $mahasiswa = Mahasiswa::create([
            'program_studi_id' => $prodi->id,
            'nim' => 'H1H024088',
            'nama' => 'Bima Sakti',
            'email' => 'bima@example.com',
            'angkatan' => 2024,
            'ipk' => 3.50,
            'aktif' => true,
        ]);

        Sanctum::actingAs(
            User::factory()->create(['peran' => 'mahasiswa']),
            ['mahasiswa:tulis']
        );

        $this->deleteJson('/api/mahasiswa/' . $mahasiswa->id)
            ->assertStatus(403);

        Sanctum::actingAs(
            User::factory()->create(['peran' => 'admin']),
            ['mahasiswa:tulis']
        );

        $this->deleteJson('/api/mahasiswa/' . $mahasiswa->id)
            ->assertStatus(200)
            ->assertJson(['sukses' => true]);

        $this->assertDatabaseMissing('mahasiswas', ['id' => $mahasiswa->id]);
    }

    public function test_login_berhasil_dan_gagal_mengembalikan_status_yang_sesuai(): void
    {
        User::factory()->create([
            'email' => 'admin@unsoed.ac.id',
            'password' => Hash::make('rahasia1234'),
            'peran' => 'admin',
        ]);

        $this->postJson('/api/auth/login', [
            'email' => 'admin@unsoed.ac.id',
            'password' => 'salah',
        ])->assertStatus(401)
            ->assertJson(['sukses' => false]);

        $this->postJson('/api/auth/login', [
            'email' => 'admin@unsoed.ac.id',
            'password' => 'rahasia1234',
        ])->assertStatus(200)
            ->assertJsonStructure([
                'sukses',
                'pesan',
                'data' => ['pengguna', 'token'],
            ]);
    }
}
