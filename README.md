## Moonlay Simple Task Management App

A simple task management application for the **Technical Test – Front-End & Back-End Developer Intern**.

- **Frontend**: React (Vite) – `moonlay_frontend`
- **Backend**: Go (Gin) – `moonlay_backend`
- **Database**: PostgreSQL – database name **`moonlay_test`**

---

### 1. Menjalankan Backend (Go + PostgreSQL)

1. Pastikan PostgreSQL berjalan dan sudah ada database:

   ```sql
   CREATE DATABASE moonlay_test;
   ```

2. (Opsional) Set environment variable kalau ingin override default:

   - `DB_HOST` (default: `localhost`)
   - `DB_PORT` (default: `5432`)
   - `DB_USER` (default: `postgres`)
   - `DB_PASSWORD` (default: `postgres`)
   - `DB_NAME` (default: `moonlay_test`)
   - `HTTP_PORT` (default: `8080`)
   - `JWT_SECRET` (default: `supersecretjwtkey`)

3. Jalankan backend:

   ```bash
   cd moonlay_backend
   go run ./cmd/server
   ```

   Backend akan expose API di `http://localhost:8080/api`.

4. Saat pertama kali jalan, backend akan auto-migrate schema dan seed satu user demo:

   - Email: `demo@moonlay.test`
   - Password: `password123`

---

### 2. Menjalankan Frontend (React + Vite)

1. Install dependency (sudah dilakukan sekali, jalankan lagi jika perlu):

   ```bash
   cd moonlay_frontend
   npm install
   ```

2. Jalankan dev server:

   ```bash
   npm run dev
   ```

3. Buka browser ke URL yang muncul di terminal (default: `http://localhost:5173`).

4. Login menggunakan akun demo:

   - Email: `demo@moonlay.test`
   - Password: `password123`

---

### 3. Fitur Backend (Ringkas)

Semua endpoint ber-prefix `http://localhost:8080/api`.

- **Autentikasi (JWT)**

  - `POST /api/auth/login`
    - Request body:
      ```json
      { "email": "demo@moonlay.test", "password": "password123" }
      ```
    - Response (200):
      ```json
      {
        "token": "<jwt-token>",
        "user": { "id": 1, "name": "Demo User", "email": "demo@moonlay.test" }
      }
      ```
    - Token dipakai di header:
      ```http
      Authorization: Bearer <jwt-token>
      ```

- **User (Assignee)**

  - `GET /api/users` – list user (id, name, email). **Butuh JWT**.

- **Task (CRUD)** – **semua butuh JWT**
  - `GET /api/tasks` – list semua task (include object `assignee`).
  - `POST /api/tasks` – buat task baru.
  - `GET /api/tasks/:id` – detail task by id.
  - `PUT /api/tasks/:id` – update task.
  - `DELETE /api/tasks/:id` – hapus task.

Contoh request body `POST/PUT /api/tasks`:

```json
{
  "title": "Contoh Task",
  "description": "Deskripsi singkat",
  "status": "TODO", // salah satu: TODO | IN_PROGRESS | DONE
  "deadline": "2026-01-15T00:00:00Z",
  "assignee_id": 1
}
```

---

### 4. Fitur Frontend (Ringkas)

- **Login sederhana** menggunakan email/password (hardcode via seed DB).
- **Daftar task** dengan kolom:
  - Judul
  - Deskripsi (ditampilkan kecil di bawah judul)
  - Status (bisa diubah via dropdown)
  - Deadline
  - Assignee (nama user)
- **Tambah / Edit / Hapus task** melalui form di sisi kanan layar.
- **Memilih assignee** via dropdown yang diisi dari endpoint `GET /api/users`.
- UI/UX minimalis dengan layout dua kolom (daftar task + form) dan tampilan gelap modern.

---

### 5. Postman Collection & ERD

- **Postman Collection**: bisa dibuat dengan menambahkan endpoint di atas, lalu export collection.
- **ERD (gambaran singkat)**:

  - `users`

    - `id` (PK)
    - `name`
    - `email` (unique)
    - `password`
    - `created_at`
    - `updated_at`

  - `tasks`
    - `id` (PK)
    - `title`
    - `description`
    - `status` (`TODO` / `IN_PROGRESS` / `DONE`)
    - `deadline`
    - `assignee_id` (FK → `users.id`)
    - `created_at`
    - `updated_at`

Anda dapat menggambar ERD ini di tool seperti `dbdiagram.io` atau `draw.io` lalu export sebagai PDF/PNG sesuai requirement.

---

### 6. Fitur Bonus: AI Chatbot (Google AI Studio / Gemini)

Backend menyediakan endpoint chatbot berbasis **Google AI Studio (Gemini)**:

- `POST /api/chat` – menjawab pertanyaan seputar data task di database. **Butuh JWT**.
  - Request body:
    ```json
    { "question": "Tampilkan semua task yang statusnya belum selesai." }
    ```
  - Response (200):
    ```json
    { "answer": "..." }
    ```

Cara kerja singkat:

- Backend mengambil semua data task (termasuk assignee) dari PostgreSQL.
- Backend menyusun prompt (instruksi + ringkasan task + pertanyaan user) dan mengirim ke **Google Generative Language API**:
  - Endpoint: `https://generativelanguage.googleapis.com/v1beta/models/{GOOGLE_MODEL}:generateContent?key={GOOGLE_API_KEY}`
  - Model default: `gemini-1.5-flash`.
- Jawaban dari Gemini dikembalikan ke frontend dan ditampilkan di panel chat.

Konfigurasi environment untuk Google AI:

- `GOOGLE_API_KEY` – **wajib**, isi dengan API key dari Google AI Studio.
- `GOOGLE_MODEL` – opsional, default: `gemini-1.5-flash`.

Frontend menampilkan panel **AI Chatbot (Gemini)** melayang yang bisa dibuka lewat tombol bulat “AI” di pojok kanan bawah. User dapat mengetik pertanyaan terkait task (status, deadline, assignee, dll), lalu jawaban AI akan muncul di panel tersebut.

#### 6.1 Cara Kerja Chatbot (Alur Lengkap)

1. User login ke aplikasi dan mendapatkan JWT.
2. Di halaman Task Manager, user menekan tombol bulat **"AI"** di kanan bawah.
3. Frontend membuka panel chat dan mengirim request `POST /api/chat` dengan body `{ "question": "..." }` dan header `Authorization: Bearer <jwt>`.
4. Backend

- Mengambil semua data task dari PostgreSQL (termasuk informasi assignee).
- Menyusun konteks dan pertanyaan, lalu (secara desain) bisa dikirim ke model Gemini melalui Google Generative Language API, atau dijawab dengan logika lokal berdasarkan data task.
- Menghasilkan jawaban dalam bentuk teks ringkas.

5. Backend mengembalikan response JSON `{ "answer": "..." }` ke frontend.
6. Frontend menampilkan teks jawaban tersebut di panel chat.

#### 6.2 Cara Menjalankan Chatbot

1. **Siapkan environment backend**

- Pastikan langkah di bagian **1. Menjalankan Backend** sudah dilakukan (database berjalan, backend `go run ./cmd/server`).
- Set environment berikut bila ingin mengaktifkan integrasi ke Google AI Studio:
  - `GOOGLE_API_KEY` → API key dari Google AI Studio.
  - `GOOGLE_MODEL` → opsional, misalnya `gemini-1.5-flash`.

2. **Jalankan frontend** (lihat bagian **2. Menjalankan Frontend**), lalu buka `http://localhost:5173`.
3. Login menggunakan akun demo atau akun lain yang sudah diregistrasi.
4. Setelah masuk ke halaman Task Manager, klik tombol **"AI"** di pojok kanan bawah.
5. Ketik pertanyaan, misalnya:

- `Tampilkan semua task yang belum selesai`
- `Task apa yang deadlinenya hari ini?`
- `Siapa assignee dari task mengerjakan ERD?`

6. Tekan tombol **"Tanyakan ke AI"** dan tunggu jawaban muncul di kotak jawaban.

---

### 7. Catatan Versi & Kompatibilitas

- **Backend** menggunakan Go `1.23`, Gin, GORM, dan driver PostgreSQL yang saling kompatibel (lihat `moonlay_backend/go.mod`).
- **Frontend** menggunakan Vite + React versi terbaru; bila muncul warning versi Node, project tetap dapat dijalankan dengan Node 20.x tetapi disarankan pakai versi terbaru sesuai rekomendasi Vite.

---

### 8. Struktur Kode (Rapi, Modular, Readable)

#### 8.1 Backend – `moonlay_backend`

```text
moonlay_backend/
├── cmd/
│   └── server/
│       └── main.go          # Entry point aplikasi HTTP server
├── internal/
│   ├── config/
│   │   └── config.go        # Konfigurasi (env, port, DB, dsb.)
│   ├── database/
│   │   ├── database.go      # Inisialisasi koneksi GORM ke PostgreSQL
│   │   └── seed.go          # Seed data awal (user demo)
│   ├── model/
│   │   ├── user.go          # Model & enum terkait user
│   │   └── task.go          # Model & enum status task
│   ├── server/
│   │   └── server.go        # Bootstrap Gin, middleware, dan routing utama
│   └── transport/
│       └── http/
│           └── handler/
│               ├── auth.go  # Handler login, generate JWT
│               ├── user.go  # Handler list user (assignee)
│               ├── task.go  # Handler CRUD task
│               ├── chat.go  # Handler chatbot (Gemini / logika lokal)
│               ├── middleware.go # Middleware (auth JWT, dsb.)
│               └── handler.go    # Helper pendaftaran route ke Gin
└── go.mod                    # Modul Go & dependency
```

**Pola umum backend**

- Lapisan **model** hanya menyimpan struktur data + enum yang merepresentasikan tabel DB.
- Lapisan **transport/http/handler** berisi handler Gin yang fokus ke logika HTTP (parse request, validasi sederhana, panggil DB, kirim response JSON).
- Lapisan **config** dan **database** memisahkan concern konfigurasi & koneksi DB dari handler sehingga kode lebih mudah dibaca dan diuji.
- Struktur folder `internal/...` membatasi penggunaan internal package agar tidak diekspos ke luar modul.

#### 8.2 Frontend – `moonlay_frontend`

```text
moonlay_frontend/
├── src/
│   ├── main.jsx             # Entry React, render <App /> ke #root
│   ├── App.jsx              # Komponen utama (routing sederhana + state auth)
│   ├── App.css              # Styling utama halaman login & Task Manager
│   ├── index.css            # Global reset & base style Vite/React
│   └── assets/              # (Opsional) aset statis seperti logo, gambar, dsb.
└── vite.config.js           # Konfigurasi Vite
```

Di dalam `App.jsx` kode dibagi menjadi beberapa komponen fungsional:

- **`AuthForm`** – menangani UI login/register, validasi sederhana, dan pemanggilan endpoint `/auth/login` & `/auth/register`.
- **`TaskPage`** – halaman utama setelah login; mengelola state task & user, memanggil API `/tasks` dan `/users`.
- **`TaskForm`** – form reusable untuk tambah/edit task.
- **`ChatPanel`** – panel chatbot melayang yang memanggil endpoint `/chat` dan menampilkan jawaban AI.

Struktur ini menjaga pemisahan tanggung jawab (separation of concerns):

- Komponen kecil dan fokus pada satu tugas → kode lebih mudah dibaca dan di-maintain.
- Style dipusatkan di `App.css` dan `index.css` sehingga tampilan konsisten di semua halaman.
