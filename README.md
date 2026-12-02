**Nama:** Earlang Rangga Purwanto  
**NRP:** 5025251054  
**Kelas:** Pemrograman Web C

# School Management App

School Management App merupakan aplikasi berbasis web sederhana yang dibuat menggunakan bahasa pemrograman Go dan database MySQL. Aplikasi ini digunakan untuk mengelola data siswa, data jurusan, serta akun pengguna.

Project ini dibuat sebagai bagian dari pembelajaran Pemrograman Web, mulai dari menghubungkan aplikasi dengan database, membuat fitur CRUD, mengatur hak akses pengguna, hingga mengimplementasikan REST API.

## Fitur Aplikasi

### 1. Manajemen Data Siswa
- Menampilkan seluruh data siswa.
- Menambahkan data siswa baru.
- Mengubah data siswa.
- Menghapus data siswa.
- Menghubungkan data siswa dengan jurusan.

### 2. Manajemen Pengguna
- Login dan logout.
- Mengelola akun pengguna.
- Memiliki dua jenis role, yaitu Admin dan Staff.
- Membatasi akses fitur berdasarkan role pengguna.

### 3. REST API
- Login dan logout melalui API.
- Melihat informasi pengguna yang sedang login.
- Mengambil data siswa dan jurusan dalam format JSON.
- Menambahkan dan mengubah data siswa.
- Menghapus data siswa dengan hak akses Admin.

### 4. Keamanan
- Autentikasi menggunakan session.
- Pembatasan masa aktif session.
- Perlindungan CSRF.
- Pembatasan percobaan login.
- Pembatasan ukuran request.
- Penggunaan HTTP security headers.
- Pengaturan cookie yang lebih aman.

## Teknologi yang Digunakan

- Go
- MySQL
- HTML
- JavaScript
- Go HTML Template

## Struktur Project

```text
school-app/
├── templates/
│   ├── api.html
│   ├── create.html
│   ├── edit.html
│   ├── index.html
│   ├── login.html
│   ├── navbar.html
│   └── users.html
├── .gitignore
├── api.go
├── auth.go
├── db.go
├── go.mod
├── go.sum
├── handlers_auth.go
├── handlers_students.go
├── handlers_users.go
├── main.go
└── security.go
```

## Cara Menjalankan Aplikasi

### 1. Clone Repository

```bash
git clone https://github.com/erlingrangga/school-app.git
cd school-app
```

### 2. Siapkan Database

Buat database MySQL dengan nama:

```sql
CREATE DATABASE db_school;
```

Selanjutnya, siapkan tabel `students`, `majors`, dan `users` sesuai struktur yang digunakan aplikasi.

### 3. Atur Koneksi Database

Aplikasi menggunakan environment variable `DB_DSN` untuk mengatur koneksi database.

Jika menggunakan XAMPP dengan username `root` dan password kosong, aplikasi sudah menyediakan konfigurasi default.

### 4. Download Dependency

```bash
go mod download
```

### 5. Jalankan Aplikasi

```bash
go run .
```

Aplikasi dapat diakses melalui browser:

```text
http://localhost:8080
```

## Daftar Endpoint API

| Method | Endpoint | Keterangan |
|---|---|---|
| POST | `/api/login` | Login pengguna |
| GET | `/api/me` | Melihat informasi pengguna |
| POST | `/api/logout` | Logout pengguna |
| GET | `/api/majors` | Mengambil data jurusan |
| GET | `/api/students` | Mengambil seluruh data siswa |
| GET | `/api/students/{id}` | Mengambil data siswa berdasarkan ID |
| POST | `/api/students` | Menambahkan data siswa |
| PUT | `/api/students/{id}` | Mengubah data siswa |
| DELETE | `/api/students/{id}` | Menghapus data siswa (Admin) |

Endpoint yang membutuhkan autentikasi harus diakses menggunakan session yang valid. Request yang mengubah data juga membutuhkan CSRF token.
