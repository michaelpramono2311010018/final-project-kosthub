KostHub API - Manajemen Apartemen & Kos-kosan

KostHub adalah RESTful API yang dirancang untuk membantu admin atau pengelola apartemen dan kos-kosan dalam memanajemen data kamar, pencatatan penyewa, hingga transaksi pembayaran bulanan secara efisien dan aman.

Project ini dibangun menggunakan Golang sebagai pemenuhan Final Project Batch 77 Golang Sanbercode.


* Fitur Utama

1. Autentikasi JWT (JSON Web Token): Melindungi endpoint transaksi agar hanya dapat diakses oleh admin yang sudah login.

2. Relational Database: Menggunakan PostgreSQL dengan struktur 4 tabel yang saling berelasi.

3. Auto-Migration: Tabel akan otomatis terbuat saat aplikasi pertama kali dijalankan.

4. CRUD Master Data: Pengelolaan data master Kamar (Rooms).

5. Transaksional Data: Pencatatan Penyewa (Tenants) dan Pembayaran (Payments) yang mengubah status kamar secara otomatis.


* Skema Database (ERD)

Database terdiri dari 4 tabel yang berelasi:

1. users: Menyimpan data kredensial admin (Register/Login).

2. rooms: Menyimpan master data kamar (Nomor kamar, harga, status).

3. tenants: Menyimpan data penyewa (Berelasi dengan rooms.id).

4. payments: Menyimpan catatan transaksi (Berelasi dengan tenants.id).


* Base URL

Lokal: http://localhost:8080

Production (Railway): https://final-project-kosthub-production.up.railway.app


* List Endpoint Tersedia (Method, Endpoint, Fungsi)

1. Authentication (Public)

- POST = /api/register = Mendaftarkan admin baru

- POST = /api/login = Login admin untuk mendapatkan Token JWT

2. Rooms (Memerlukan Bearer Token JWT)

- POST = /api/rooms = Menambah data kamar baru

- GET = /api/rooms = Melihat daftar seluruh kamar

- PUT = /api/rooms/:id = Mengupdate detail kamar

- DELETE = /api/rooms/:id = Menghapus data kamar

3. Tenants (Memerlukan Bearer Token JWT)

- POST = /api/tenants = Menambahkan penyewa baru (Otomatis ubah status kamar)

- GET = /api/tenants = Melihat daftar seluruh penyewa

4. Payments (Memerlukan Bearer Token JWT)

- POST = /api/payments = Mencatat transaksi pembayaran penyewa

- GET = /api/payments = Melihat daftar seluruh transaksi pembayaran


* Tech Stack

- Language: Golang

- Framework: Gin-Gonic

- Database: PostgreSQL

- Security: JWT (JSON Web Token) & Bcrypt

- Deployment: Railway


* Dibuat untuk Final Project Batch 77 Golang Sanbercode 2026