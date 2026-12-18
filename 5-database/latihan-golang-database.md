agy --conversation=b02b308b-3091-4859-bbf7-848b06927e35

# Latihan Golang Database — Kasus Nyata 🗄️

Sama seperti latihan channel & context: kamu harus **menulis kode sendiri**, saya cuma kasih skenario, syarat, dan panduan cara mengerjakannya (tanpa kode jawaban). Semua konsepnya sudah ada di `database.go`, `sql_test.go`, `entity/comment.go`, `repository/comment-repository.go`, `repository/comment-repository-impl.go`, dan `repository/comment-repository_test.go` yang sudah kamu pelajari.

---

## Latihan 1: Membuka Pintu Gudang Data Toko Online

**Konsep yang dilatih:** `sql.Open()`, DSN (Data Source Name), `parseTime=true`, connection pool (`SetMaxIdleConns`, `SetMaxOpenConns`, `SetConnMaxIdleTime`, `SetConnMaxLifetime`), dan `defer db.Close()`.

**Skenario:** Kamu baru bergabung sebagai backend developer di startup toko online "TokoKita". Tugas pertamamu adalah menyiapkan koneksi ke database MySQL yang akan dipakai oleh seluruh aplikasi. Bos kamu memberikan syarat: koneksi harus diatur supaya tidak boros (ada batas kasir yang buka, ada batas berapa lama kasir boleh menganggur, dll — bayangkan connection pool itu seperti **antrian kasir di supermarket**).

**Syarat program:**

1. Buat fungsi `GetConnection() *sql.DB` yang membuka koneksi ke database MySQL menggunakan driver `mysql`. DSN-nya harus menyertakan parameter `parseTime=true` (supaya kolom tanggal di MySQL otomatis jadi tipe `time.Time` di Go, tidak perlu parsing manual).
2. Atur connection pool-nya:
   - Maksimal **10 koneksi menganggur** (idle) — ini seperti kasir yang sudah buka tapi belum ada pelanggan, jumlahnya jangan terlalu banyak biar tidak boros.
   - Maksimal **100 koneksi terbuka** total — ini batas kasir yang boleh buka bersamaan, kalau sudah penuh, pelanggan baru harus antri.
   - Koneksi yang menganggur lebih dari **5 menit** harus ditutup otomatis — kasir yang bengong 5 menit tanpa pelanggan, mending istirahat dulu.
   - Semua koneksi punya **umur maksimal 60 menit** — bahkan kasir yang sibuk pun harus diganti shift setelah 1 jam, supaya koneksinya segar.
3. Buat fungsi test `TestGetConnection` yang memanggil `GetConnection()`, pastikan koneksinya benar-benar bisa terhubung ke database (ada cara khusus untuk menguji ini — bukan cuma memanggil `sql.Open` saja, karena `sql.Open` sebenarnya **belum benar-benar terhubung**, dia cuma menyiapkan pool-nya), lalu tutup koneksinya.

**Panduan mengerjakan:**

- `sql.Open` menerima dua parameter: nama driver (`"mysql"`) dan DSN (string yang berisi username, password, host, port, nama database, dan parameter tambahan). Perhatikan format DSN di `database.go` yang sudah kamu pelajari — khususnya bagian `parseTime=true` di akhir.
- Perhatikan bahwa `sql.Open` sebenarnya **tidak langsung** mencoba menghubungi database — dia cuma membuat objek pool koneksi. Kalau username/password salah, `sql.Open` **tidak akan error**. Untuk benar-benar menguji apakah koneksi berfungsi, kamu butuh method lain dari `*sql.DB` yang secara aktif mengirim "ping" ke database. Coba cari method yang namanya mengandung kata "ping".
- Setiap fungsi yang menerima `*sql.DB` harus bertanggung jawab menutupnya kalau sudah selesai — gunakan `defer db.Close()`. Ini seperti menutup keran air setelah selesai dipakai, supaya tidak ada kebocoran resource.
- Import driver MySQL menggunakan blank import: `_ "github.com/go-sql-driver/mysql"`. Tanda underscore (`_`) artinya kamu tidak memanggil fungsi apapun dari package itu secara langsung, tapi package itu **harus tetap di-import** karena dia mendaftarkan dirinya sendiri sebagai driver saat program dimulai (lewat fungsi `init()` internal-nya).
- Hati-hati dengan satuan waktu di `SetConnMaxLifetime` dan `SetConnMaxIdleTime` — keduanya menerima `time.Duration`. Kalau kamu cuma tulis angka `5` tanpa satuan (misalnya `SetConnMaxLifetime(5)`), itu berarti **5 nanosecond** (sepersemiliar detik!) bukan 5 menit. Selalu pakai satuan yang eksplisit, misalnya `5 * time.Minute`.

---

## Latihan 2: Mendaftarkan Pelanggan Baru (INSERT Aman)

**Konsep yang dilatih:** `db.ExecContext()` untuk INSERT, `context.Background()`, parameterized query (`?`) vs string concatenation, dan bahaya SQL Injection.

**Skenario:** Toko online "TokoKita" butuh fitur registrasi pelanggan. Kamu harus membuat fungsi yang memasukkan data pelanggan baru ke tabel `customers`. Karena data ini datang dari input pengguna (nama, email), kamu harus pastikan query-nya **aman dari serangan SQL Injection** — bayangkan ada pengguna jahat yang mengisi nama mereka dengan `"hacker'; DROP TABLE customers; #"` — kalau kamu asal menggabungkan input ke string query, perintah berbahaya itu bisa ikut dieksekusi oleh database!

**Syarat program:**

1. Buat tabel `customers` di MySQL dengan kolom:
   - `id` VARCHAR(100), PRIMARY KEY
   - `name` VARCHAR(100), NOT NULL
2. Buat fungsi test `TestInsertCustomer` yang memasukkan satu pelanggan baru (misalnya id: `"cust-001"`, name: `"Budi Santoso"`) ke tabel `customers` menggunakan `db.ExecContext()` dengan **parameterized query** (pakai tanda `?` sebagai placeholder).
3. Buat fungsi test kedua `TestInsertCustomerUnsafe` yang **sengaja** memperlihatkan cara yang SALAH: gabungkan input langsung ke string query (tanpa `?`), lalu di username-nya masukkan string yang mengandung tanda kutip tunggal (`'`) dan komentar SQL (`#`). Cetak query yang dihasilkan ke layar supaya kamu bisa lihat sendiri betapa bahayanya string concatenation — fungsi ini **jangan sampai benar-benar dijalankan** ke database sungguhan (cukup cetak query-nya saja, jangan panggil `ExecContext`), karena kalau dijalankan bisa merusak data.

**Panduan mengerjakan:**

- `ExecContext` dipakai untuk query yang **tidak mengembalikan baris data** — seperti INSERT, UPDATE, DELETE. Kalau kamu butuh **membaca** data hasil query (SELECT), yang dipakai bukan `ExecContext` melainkan `QueryContext` (ini nanti di latihan berikutnya).
- Parameterized query bekerja dengan cara: kamu tulis query dengan tanda `?` di tempat yang seharusnya diisi data, lalu data sesungguhnya dikirim sebagai argumen tambahan di belakang query. Contoh pola: `db.ExecContext(ctx, "INSERT INTO ... VALUES(?, ?)", nilaiPertama, nilaiKedua)`. Database akan memperlakukan isi `nilaiPertama` dan `nilaiKedua` sebagai **data murni**, bukan perintah SQL — jadi apapun isi variabelnya (mau ada tanda kutip, titik koma, atau perintah DROP TABLE sekalipun), semuanya cuma dianggap teks biasa.
- Perhatikan bagaimana `TestSqlInjection` dan `TestSqlQueryParams` yang sudah kamu pelajari mendemonstrasikan perbedaan ini — satu versi rentan dibobol, satu versi aman.
- `context.Background()` dipakai sebagai context "akar" yang paling sederhana — tidak punya batas waktu, tidak bisa dibatalkan, tidak membawa data. Untuk sekarang ini cukup, nanti di latihan yang lebih kompleks kamu bisa pakai context yang lebih canggih.

---

## Latihan 3: Menampilkan Daftar Pelanggan di Dashboard Admin

**Konsep yang dilatih:** `db.QueryContext()` untuk SELECT, `rows.Next()` + `rows.Scan()`, `defer rows.Close()`, dan membaca banyak baris hasil query.

**Skenario:** Admin toko online "TokoKita" butuh melihat **daftar semua pelanggan** di halaman dashboard. Kamu harus mengambil data dari tabel `customers` dan mencetak setiap pelanggan satu per satu. Bayangkan `rows` itu seperti **gulungan kertas kasir** — kamu harus membuka gulungannya baris per baris (`rows.Next()`), membaca isi tiap baris (`rows.Scan()`), dan setelah selesai, menutup gulungannya (`rows.Close()`) supaya tidak ada resource yang tertinggal terbuka.

**Syarat program:**

1. Pastikan sudah ada beberapa data pelanggan di tabel `customers` (bisa dimasukkan manual lewat MySQL atau pakai fungsi insert dari Latihan 2).
2. Buat fungsi test `TestGetAllCustomers` yang menjalankan query `SELECT id, name FROM customers`, lalu loop semua baris hasilnya dan cetak id serta name setiap pelanggan.
3. Pastikan:
   - `rows` ditutup setelah selesai dipakai (pakai `defer`)
   - Error dari `QueryContext` dicek
   - Error dari `rows.Scan()` dicek — jangan diabaikan!

**Panduan mengerjakan:**

- `QueryContext` mengembalikan dua nilai: `*sql.Rows` (kumpulan baris hasil query) dan `error`. Kalau query-nya salah (misalnya nama tabel tidak ada), error ini yang akan berisi pesannya.
- Setelah mendapat `rows`, kamu harus **segera** pasang `defer rows.Close()` — ini memastikan koneksi yang dipakai untuk query ini dikembalikan ke pool setelah selesai, meskipun terjadi error di tengah jalan. Kalau lupa menutupnya, koneksi itu "dipegang terus" dan lama-kelamaan pool-nya habis.
- `rows.Next()` mengembalikan `true` kalau masih ada baris berikutnya, `false` kalau sudah habis. Jadi kamu pakai `for rows.Next() { ... }` untuk membaca semua baris.
- `rows.Scan()` membaca kolom-kolom dari baris saat ini dan menyimpannya ke variabel-variabel yang kamu berikan (lewat pointer `&`). **Urutan variabelnya harus sama persis** dengan urutan kolom di query SELECT. Kalau di SELECT kamu tulis `id, name`, maka di Scan juga harus `&id, &name` — bukan `&name, &id`.
- Perhatikan bahwa `rows.Scan()` mengembalikan `error` — di source code `comment-repository-impl.go` yang kamu pelajari, error ini **diabaikan** (tidak ditangkap ke variabel). Ini praktik yang tidak baik. Di latihan ini, **tangkap dan periksa** error dari Scan.

---

## Latihan 4: Profil Pelanggan Lengkap dengan Kolom yang Boleh Kosong

**Konsep yang dilatih:** `sql.NullString`, `sql.NullTime`, `time.Time`, dan menangani kolom NULL dari database.

**Skenario:** Toko online "TokoKita" memperluas data pelanggan — sekarang ada email, saldo, rating, tanggal lahir, status menikah, dan tanggal daftar. Masalahnya: tidak semua pelanggan mengisi **email** dan **tanggal lahir**. Di database, kolom yang tidak diisi nilainya adalah NULL. Di Go, tipe `string` biasa **tidak bisa** menampung NULL — kalau kamu coba Scan kolom NULL ke variabel `string`, program akan error. Kamu butuh tipe data khusus yang bisa menampung "ada isi" atau "kosong (NULL)".

**Syarat program:**

1. Buat (atau modifikasi) tabel `customers` di MySQL supaya punya kolom lengkap:
   - `id` VARCHAR(100), PRIMARY KEY
   - `name` VARCHAR(100), NOT NULL
   - `email` VARCHAR(100), boleh NULL
   - `balance` INT, default 0
   - `rating` DOUBLE, default 0
   - `birth_date` DATE, boleh NULL
   - `married` BOOLEAN, default false
   - `created_at` TIMESTAMP, default CURRENT_TIMESTAMP
2. Masukkan minimal 2 data pelanggan: satu yang **semua kolomnya terisi**, dan satu lagi yang **email dan birth_date-nya NULL**.
3. Buat fungsi test `TestGetCustomerDetail` yang menjalankan query SELECT untuk semua kolom, lalu loop hasilnya dan cetak setiap field pelanggan. Untuk field yang bisa NULL, cetak `"(tidak diisi)"` kalau ternyata NULL, atau cetak isinya kalau memang ada.

**Panduan mengerjakan:**

- Di Go, ada tipe-tipe khusus dari package `database/sql` untuk menangani NULL:
  - `sql.NullString` → untuk kolom string yang bisa NULL. Struct ini punya dua field: `String` (isinya) dan `Valid` (true kalau ada isi, false kalau NULL).
  - `sql.NullTime` → sama tapi untuk kolom tanggal/waktu.
  - Ada juga `sql.NullInt64`, `sql.NullFloat64`, `sql.NullBool` — tapi untuk latihan ini, kolom `balance`, `rating`, `married`, dan `created_at` semuanya NOT NULL (selalu terisi), jadi bisa pakai tipe Go biasa (`int32`, `float64`, `bool`, `time.Time`).
- Setelah Scan, untuk mengecek apakah sebuah `sql.NullString` berisi data atau NULL, cek field `Valid`-nya: kalau `true`, ambil datanya dari field `String`; kalau `false`, artinya NULL. Perhatikan pola ini di `TestQuerySqlComplex` yang sudah kamu pelajari.
- Ingat bahwa supaya kolom `DATE`/`DATETIME`/`TIMESTAMP` bisa langsung di-Scan ke `time.Time` (atau `sql.NullTime`), DSN koneksimu harus menyertakan `parseTime=true` — kalau tidak, driver MySQL akan mengembalikan tanggal sebagai `[]byte` (data mentah) dan Scan ke `time.Time` akan gagal.

---

## Latihan 5: Sistem Nomor Pesanan Otomatis (Auto Increment)

**Konsep yang dilatih:** Auto increment, `result.LastInsertId()`, dan `sql.Result`.

**Skenario:** Setiap kali pelanggan "TokoKita" membuat pesanan baru, sistem harus secara otomatis memberikan **nomor pesanan yang unik dan berurutan** — pelanggan tidak perlu (dan tidak boleh) menentukan sendiri nomor pesanannya. Di database, ini diurus oleh kolom auto increment: setiap INSERT baru, database otomatis memberikan ID berikutnya (1, 2, 3, ...). Setelah INSERT, kamu perlu tahu ID berapa yang baru saja diberikan — misalnya untuk dikembalikan ke pelanggan sebagai "Nomor Pesanan Anda: #42".

**Syarat program:**

1. Buat tabel `orders` di MySQL:
   - `id` INT, AUTO_INCREMENT, PRIMARY KEY
   - `customer_email` VARCHAR(100), NOT NULL
   - `product_name` VARCHAR(200), NOT NULL
   - `quantity` INT, NOT NULL
2. Buat fungsi test `TestCreateOrder` yang:
   - INSERT satu pesanan baru (misalnya: email `"budi@tokoku.com"`, produk `"Sepatu Running"`, qty `2`) menggunakan parameterized query
   - Ambil ID yang baru saja di-generate oleh database lewat `result.LastInsertId()`
   - Cetak pesan `"Pesanan berhasil dibuat dengan nomor: #<id>"`
3. Jalankan test ini **3 kali berturut-turut** dan perhatikan bahwa ID-nya selalu naik (tidak pernah sama) — ini membuktikan auto increment bekerja.

**Panduan mengerjakan:**

- `db.ExecContext()` mengembalikan dua nilai: `sql.Result` dan `error`. Objek `sql.Result` ini punya dua method penting:
  - `LastInsertId()` → mengembalikan ID terakhir yang di-generate oleh auto increment. **Ini yang kamu butuhkan di latihan ini.**
  - `RowsAffected()` → mengembalikan jumlah baris yang terpengaruh oleh query (berguna untuk UPDATE/DELETE untuk tahu "berapa baris yang berhasil diubah/dihapus").
- Perhatikan bahwa `LastInsertId()` juga mengembalikan `error` — jadi kamu harus menangani kedua return value-nya.
- Di query INSERT untuk tabel auto increment, kamu **tidak perlu** menyebutkan kolom `id` — database yang mengurusnya. Jadi query-nya cuma menyebutkan kolom-kolom lain saja.
- Perhatikan pola ini di `TestAutoIncrement` yang sudah kamu pelajari — konsepnya persis sama, cuma skenarionya diganti dari komentar menjadi pesanan.

---

## Latihan 6: Mengirim Notifikasi Massal dengan Prepared Statement

**Konsep yang dilatih:** `db.PrepareContext()`, `statement.ExecContext()`, `defer statement.Close()`, dan efisiensi prepared statement untuk operasi berulang.

**Skenario:** Toko online "TokoKita" mau mengirim **notifikasi promo** ke 15 pelanggan sekaligus. Setiap notifikasi dicatat di database (siapa penerimanya, isi pesannya). Kalau kamu pakai `db.ExecContext` biasa di dalam loop, setiap iterasi database harus: (1) terima query, (2) parsing query, (3) optimasi, (4) eksekusi. Parsing dan optimasi itu **sama persis** setiap iterasi karena query-nya sama — cuma datanya yang beda. Dengan **prepared statement**, proses parsing & optimasi dilakukan **sekali saja** di awal, lalu setiap iterasi tinggal mengirim data baru saja — jauh lebih efisien, seperti menyiapkan **template surat** sekali lalu cuma ganti nama penerima berulang kali.

**Syarat program:**

1. Buat tabel `notifications` di MySQL:
   - `id` INT, AUTO_INCREMENT, PRIMARY KEY
   - `customer_email` VARCHAR(100), NOT NULL
   - `message` TEXT, NOT NULL
2. Buat fungsi test `TestBulkNotification` yang:
   - Menyiapkan prepared statement **sekali** di awal (pakai `db.PrepareContext`)
   - Loop 15 kali, dan di setiap iterasi: jalankan `statement.ExecContext` dengan data email dan pesan yang berbeda-beda (misalnya `"user1@tokoku.com"`, `"user2@tokoku.com"`, dst)
   - Ambil `LastInsertId()` dari setiap INSERT dan cetak `"Notifikasi #<id> terkirim ke <email>"`
   - Pastikan prepared statement ditutup setelah selesai (pakai `defer`)

**Panduan mengerjakan:**

- Alurnya: buat prepared statement dengan `db.PrepareContext(ctx, query)` → ini mengembalikan `*sql.Stmt` dan `error`. Objek `*sql.Stmt` inilah "template"-nya. Setelah itu, kamu bisa memanggil `statement.ExecContext(ctx, data1, data2)` berkali-kali dengan data yang berbeda — tanpa perlu mengirim ulang query-nya.
- Jangan lupa `defer statement.Close()` segera setelah kamu mendapatkan statement-nya. Kalau tidak ditutup, database tetap menyimpan template query ini di memorinya, dan lama-kelamaan bisa kehabisan memori (memory leak).
- Perhatikan bahwa prepared statement ini tetap **harus** menggunakan parameterized query (`?`) — prepared statement bukan pengganti parameterized query, melainkan **pelengkap** yang menambah efisiensi. Keduanya bisa (dan seharusnya) dipakai bersamaan.
- Pola ini sudah ditunjukkan lengkap di `TestPrepareStatement` yang kamu pelajari, tapi konteksnya diganti dari komentar menjadi notifikasi promo.
- Eksperimen tambahan (opsional): coba bandingkan kecepatan eksekusi antara prepared statement vs `ExecContext` biasa di dalam loop, misalnya dengan `time.Since(start)` — kamu akan melihat prepared statement lebih cepat, terutama kalau jumlah iterasinya banyak.

---

## Latihan 7: Checkout Keranjang Belanja dengan Transaksi Database

**Konsep yang dilatih:** `db.Begin()`, `tx.ExecContext()`, `tx.Commit()`, `tx.Rollback()`, dan prinsip atomicity ("semua atau tidak sama sekali").

**Skenario:** Saat pelanggan "TokoKita" melakukan **checkout**, ada beberapa hal yang harus terjadi secara bersamaan: (1) semua item di keranjang dicatat sebagai pesanan, (2) stok produk dikurangi, (3) saldo pelanggan dipotong. Ketiga langkah ini **harus berhasil semua atau gagal semua** — tidak boleh setengah-setengah. Bayangkan kalau saldo sudah dipotong tapi pesanan gagal dicatat: pelanggan kehilangan uang tanpa dapat barang! Di sinilah **transaksi database** dipakai — semua operasi dibungkus jadi satu paket, dan kalau ada yang gagal di tengah jalan, semuanya dibatalkan (rollback) seolah tidak pernah terjadi.

**Syarat program:**

1. Gunakan tabel `orders` dari Latihan 5 (atau buat ulang kalau perlu).
2. Buat fungsi test `TestCheckoutSuccess` yang mensimulasikan checkout **berhasil**:
   - Mulai transaksi (`db.Begin()`)
   - INSERT 3 pesanan berbeda ke tabel `orders` — **semua lewat objek `tx`**, bukan lewat `db`
   - Commit transaksi (`tx.Commit()`)
   - Setelah commit, jalankan query SELECT (lewat `db`, di luar transaksi) untuk membuktikan bahwa ketiga pesanan **benar-benar tersimpan** di database
3. Buat fungsi test `TestCheckoutFailed` yang mensimulasikan checkout **gagal** dan di-rollback:
   - Mulai transaksi
   - INSERT 3 pesanan — semuanya lewat `tx`
   - **Jangan** commit — panggil `tx.Rollback()` sebagai gantinya (mensimulasikan ada langkah lain yang gagal, misalnya saldo tidak cukup)
   - Setelah rollback, jalankan query SELECT untuk membuktikan bahwa ketiga pesanan **tidak ada** di database (atau database kembali ke keadaan sebelum transaksi dimulai)

**Panduan mengerjakan:**

- Konsep intinya: `db.Begin()` membuat sebuah "zona aman" (transaksi). Semua operasi yang dijalankan lewat objek `tx` yang dikembalikan oleh `Begin()` itu **belum benar-benar permanen** sampai kamu memanggil `tx.Commit()`. Selama belum di-commit, semuanya masih bisa "dihapus" dengan `tx.Rollback()`.
- **PENTING**: Semua operasi dalam transaksi harus lewat objek `tx` (`tx.ExecContext`, `tx.QueryContext`), **bukan** lewat `db` (`db.ExecContext`, `db.QueryContext`). Kalau kamu pakai `db`, operasi itu berjalan **di luar transaksi** dan tidak bisa di-rollback — ini kesalahan yang sangat umum dan susah di-debug karena tidak menghasilkan error, tapi datanya tetap tersimpan meskipun kamu panggil rollback.
- Pola yang bagus: setelah `db.Begin()`, langsung pasang `defer tx.Rollback()`. Kalau nanti `tx.Commit()` sudah dipanggil duluan, `Rollback()` setelahnya **tidak akan berbuat apa-apa** (aman, tidak error). Tapi kalau ada panic atau error sebelum sempat commit, `defer` memastikan transaksi pasti di-rollback — tidak ada yang "menggantung".
- Perhatikan di `TestTransaction` yang sudah kamu pelajari: kode itu INSERT 10 data lalu **sengaja** memanggil `Rollback()` — artinya tidak satupun data yang tersimpan. Di latihan ini, kamu membuat **dua versi**: satu yang commit (data tersimpan), satu yang rollback (data tidak tersimpan), supaya kamu bisa membuktikan sendiri perbedaannya.
- Untuk membuktikan data tersimpan/tidak, kamu bisa pakai query SELECT sederhana dengan `db.QueryContext` setelah commit/rollback — hitung jumlah baris yang dikembalikan, atau cari berdasarkan email/nama produk yang unik.

---

## Latihan 8: Membangun Repository Produk Lengkap (Entity, Interface, Implementation)

**Konsep yang dilatih:** Entity struct, repository interface, repository implementation (struct + method), constructor function, `ExecContext`, `QueryContext`, `LastInsertId()`, `rows.Scan()` error handling, `rows.Err()`, `defer rows.Close()`, dan test yang benar (`t.Fatal` bukan `panic`).

**Skenario:** Toko online "TokoKita" butuh **katalog produk**. Kamu diminta membangun layer repository yang bersih: ada entity (representasi data produk), ada interface (kontrak apa saja yang bisa dilakukan), ada implementasi (kode sesungguhnya yang berinteraksi dengan database), dan ada constructor (fungsi untuk membuat instance repository). Ini adalah pola **Repository Pattern** — memisahkan "cara akses data" dari "logika bisnis", supaya kalau suatu hari kamu ganti dari MySQL ke PostgreSQL (atau bahkan ke file JSON), cukup ganti implementasinya saja tanpa mengubah kode bisnis.

**Syarat program:**

1. Buat tabel `products` di MySQL:
   - `id` INT, AUTO_INCREMENT, PRIMARY KEY
   - `name` VARCHAR(200), NOT NULL
   - `price` BIGINT, NOT NULL
   - `stock` INT, default 0
   - `description` TEXT, boleh NULL
   - `created_at` TIMESTAMP, default CURRENT_TIMESTAMP

2. Buat file `entity/product.go` berisi struct `Product` dengan field yang merepresentasikan kolom-kolom tabel di atas. Perhatikan bahwa `description` boleh NULL — pilih tipe data yang tepat (ingat pelajaran `sql.NullString` dari Latihan 4).

3. Buat file `repository/product-repository.go` berisi interface `ProductRepository` dengan method:
   - `Insert(ctx context.Context, product entity.Product) (entity.Product, error)`
   - `FindById(ctx context.Context, id int32) (entity.Product, error)`
   - `FindAll(ctx context.Context) ([]entity.Product, error)`

4. Buat file `repository/product-repository-impl.go` berisi:
   - Struct `productRepositoryImpl` yang menyimpan `*sql.DB`
   - Implementasi ketiga method di atas
   - Constructor function `NewProductRepository(db *sql.DB) ProductRepository`

5. Buat file `repository/product-repository_test.go` berisi test untuk ketiga method. **Perbaiki** kekurangan yang ada di test repository komentar yang sudah kamu pelajari:
   - Pakai `t.Fatal(err)` atau `t.Fatalf(...)` untuk error, **jangan** `panic`
   - Lakukan pengecekan/assertion terhadap hasilnya (misalnya `result.Id` harus lebih dari 0 setelah insert), **jangan** cuma `fmt.Println`
   - Test `FindById` dengan ID yang tidak ada — pastikan error-nya dikembalikan dengan benar

**Panduan mengerjakan:**

- **Entity struct** cukup struct biasa dengan field-field publik (huruf besar di awal). Lihat pola `entity/comment.go` — bedanya di sini kamu punya lebih banyak field, dan `description` butuh tipe khusus untuk handle NULL. Ingat: `sql.NullString` butuh import `"database/sql"` di file entity-nya.
- **Interface** adalah "kontrak" — dia cuma mendefinisikan **apa** yang bisa dilakukan (nama method, parameter, return value), tanpa bilang **bagaimana** caranya. Lihat pola `CommentRepository` interface. Interface ini yang akan dipakai oleh kode bisnis — mereka tidak perlu tahu (dan tidak seharusnya tahu) apakah di belakang layar datanya diambil dari MySQL, PostgreSQL, atau file teks.
- **Implementation struct** (`productRepositoryImpl`) menyimpan `*sql.DB` sebagai field. Setiap method diimplementasikan sebagai **method receiver** dari struct ini (`func (repo *productRepositoryImpl) Insert(...)`). Di dalam method inilah kamu menulis query SQL yang sesungguhnya.
- **Constructor** (`NewProductRepository`) mengembalikan **interface** (bukan struct) — ini penting! Dengan begini, siapapun yang memanggil constructor hanya tahu tentang interface-nya, tidak tahu (dan tidak perlu tahu) tentang struct implementasinya. Lihat pola `NewCommentRepository`.
- Untuk method `Insert`: pakai `ExecContext` dengan parameterized query, lalu ambil `LastInsertId()` dan set ke field `Id` dari entity sebelum mengembalikannya.
- Untuk method `FindById`: pakai `QueryContext` dengan parameterized query. **PENTING**: Tangkap error dari `rows.Scan()` — di source code `comment-repository-impl.go`, error Scan **diabaikan** (ini kekurangan yang harus kamu perbaiki). Kalau Scan gagal tapi kamu tidak tangkap error-nya, struct yang dikembalikan akan berisi data kosong/salah tanpa peringatan apapun.
- Untuk method `FindAll`: setelah loop `rows.Next()`, jangan lupa cek `rows.Err()` — ini menangkap error yang mungkin terjadi **selama proses iterasi** (bukan error dari query awal). Misalnya, kalau koneksi ke database putus di tengah-tengah pembacaan baris, error-nya baru muncul di `rows.Err()`, bukan di `QueryContext`.
- **Di file test**: Jangan pakai `panic` untuk menangani error. Di source code `comment-repository_test.go`, ada `panic("err")` — ini salah dua kali: (1) yang di-panic adalah string `"err"`, bukan variabel `err` yang berisi pesan error sesungguhnya, (2) `panic` menghentikan **seluruh program**, bukan cuma test yang sedang berjalan. Pakai `t.Fatal(err)` sebagai gantinya — ini menghentikan **test ini saja** dan test lain tetap jalan. Dan jangan cuma `fmt.Println(result)` — itu cuma cetak ke layar tanpa memverifikasi apapun. Lakukan pengecekan: misalnya setelah Insert, periksa apakah `result.Id > 0`.

---

## Latihan 9: Transfer Saldo antar Pelanggan (Transaksi + Repository)

**Konsep yang dilatih:** Kombinasi transaksi database (`Begin`, `Commit`, `Rollback`) dengan repository pattern, parameterized query dalam transaksi, dan error handling yang menyeluruh.

**Skenario:** "TokoKita" menambahkan fitur **e-wallet** — pelanggan bisa menyimpan saldo dan mentransfer ke pelanggan lain. Transfer saldo itu **operasi kritis** karena melibatkan perubahan dua data sekaligus: saldo pengirim dikurangi, saldo penerima ditambah. Kalau langkah kedua gagal setelah langkah pertama berhasil, uang "menghilang" — pengirim sudah kehilangan saldo tapi penerima belum dapat. Di sinilah transaksi database menyelamatkan: kalau ada yang gagal, semuanya dibatalkan (rollback), seolah transfer tidak pernah terjadi.

**Syarat program:**

1. Buat tabel `wallets` di MySQL:
   - `id` INT, AUTO_INCREMENT, PRIMARY KEY
   - `customer_name` VARCHAR(100), NOT NULL
   - `balance` BIGINT, default 0

2. Masukkan 2 data wallet: `"Budi"` dengan saldo `100000`, dan `"Ani"` dengan saldo `50000`.

3. Buat fungsi `TransferSaldo(db *sql.DB, ctx context.Context, fromId int32, toId int32, amount int64) error` yang:
   - Memulai transaksi
   - SELECT saldo pengirim (lewat `tx`, bukan `db`!) — kalau saldo kurang dari `amount`, rollback dan return error
   - UPDATE saldo pengirim: kurangi dengan `amount` (lewat `tx`)
   - UPDATE saldo penerima: tambah dengan `amount` (lewat `tx`)
   - Commit kalau semua berhasil, Rollback kalau ada error di langkah manapun
   - Semua query pakai parameterized query (`?`)

4. Buat test untuk 3 skenario:
   - `TestTransferSuccess` — Budi transfer Rp30.000 ke Ani. Setelah transfer, cek: saldo Budi harus 70.000, saldo Ani harus 80.000.
   - `TestTransferInsufficientBalance` — Budi transfer Rp999.999 ke Ani (saldo tidak cukup). Pastikan error dikembalikan **dan** saldo keduanya **tidak berubah**.
   - `TestTransferToInvalidId` — Transfer ke ID wallet yang tidak ada. Pastikan error dikembalikan dan saldo pengirim tidak berubah.

**Panduan mengerjakan:**

- Ingat aturan emas transaksi: **semua operasi harus lewat `tx`**, bukan `db`. Kalau kamu SELECT lewat `db`, data yang kamu baca mungkin sudah berubah oleh proses lain sebelum kamu sempat UPDATE lewat `tx` — ini disebut _race condition_. Lewat `tx`, semua operasimu berada di "zona terisolasi" yang konsisten.
- Pola yang direkomendasikan untuk menghindari lupa rollback:
  ```
  tx mulai → defer tx.Rollback() → ... lakukan operasi ... → tx.Commit()
  ```
  Dengan `defer tx.Rollback()`, kalau ada error di manapun sebelum Commit, Rollback otomatis dipanggil saat fungsi berakhir. Kalau Commit sudah dipanggil duluan, Rollback setelahnya tidak berbuat apa-apa (aman).
- Untuk SELECT saldo di dalam transaksi, kamu bisa pakai `tx.QueryContext` lalu `rows.Next()` + `rows.Scan()` seperti biasa — bedanya cuma pakai `tx` bukan `db`.
- Untuk UPDATE, pakai `tx.ExecContext`. Setelah UPDATE, kamu bisa cek `result.RowsAffected()` — kalau hasilnya 0, berarti tidak ada baris yang di-update (mungkin ID-nya tidak ada), dan ini bisa kamu perlakukan sebagai error.
- Di test `TestTransferInsufficientBalance`, setelah memanggil `TransferSaldo` dan mendapat error, lakukan SELECT ulang untuk membuktikan saldo **benar-benar tidak berubah** — ini membuktikan bahwa rollback bekerja dengan benar.

---

## Latihan 10 (Bonus, Konseptual): Kenapa `sql.Open` Belum Benar-benar Terhubung

**Konsep yang dilatih:** Memahami perilaku lazy connection di `sql.Open`, perbedaan `sql.Open` vs `db.Ping`, dan kenapa connection pool itu "pool" bukan "koneksi tunggal".

**Skenario & tugas:** Ini bukan latihan menulis kode besar, tapi latihan **memahami dan menjelaskan** perilaku koneksi database di Go. Buka kembali `database.go` dan `database_test.go` yang sudah kamu pelajari.

**Tugas:** Jawab pertanyaan-pertanyaan ini (tuliskan jawabanmu di komentar Go atau di file teks):

1. Kalau kamu menulis `sql.Open("mysql", "user:SALAH@localhost/db_tidak_ada")` dengan username dan nama database yang **salah**, apakah `sql.Open` akan mengembalikan error? Kenapa?

2. `GetConnection()` di `database.go` membuat connection pool baru setiap kali dipanggil. Kalau di test kamu memanggil `GetConnection()` di 5 fungsi test berbeda, berarti ada **5 pool** terpisah. Apa masalahnya kalau di aplikasi nyata (bukan test) kamu juga membuat pool baru setiap kali ada request masuk?

3. Perhatikan bahwa `database_test.go` punya DSN **tanpa** `parseTime=true`, tapi `database.go` punya. Kalau kamu menjalankan query SELECT yang mengambil kolom `TIMESTAMP` menggunakan koneksi dari `database_test.go` (tanpa `parseTime`), lalu coba Scan ke variabel `time.Time`, apa yang terjadi?

4. Di `database.go`, kenapa `SetMaxIdleConns(10)` dan `SetMaxOpenConns(100)` nilainya berbeda? Kenapa tidak disamakan saja keduanya jadi 100?

**Panduan mengerjakan:**

- Untuk pertanyaan 1: `sql.Open` itu **malas** (lazy). Dia cuma memvalidasi format DSN dan menyiapkan pool-nya di memori — dia **belum** mencoba menghubungi server database sama sekali. Koneksi sesungguhnya baru dibuat saat kamu pertama kali menjalankan query, Ping, atau operasi lain yang butuh koneksi nyata. Jadi meskipun username salah, `sql.Open` tetap return nil error.
- Untuk pertanyaan 2: Bayangkan tiap pool bisa membuka sampai `MaxOpenConns` koneksi. Kalau `MaxOpenConns = 100` dan kamu punya 5 pool, potensinya 500 koneksi ke database — padahal MySQL default cuma mengizinkan ~151 koneksi. Dalam aplikasi nyata, pool sebaiknya dibuat **sekali** saat aplikasi mulai, lalu dipakai bersama-sama oleh semua handler/request.
- Untuk pertanyaan 3: Tanpa `parseTime=true`, driver MySQL mengembalikan kolom tanggal sebagai `[]byte`. Kalau kamu coba Scan `[]byte` ke variabel `time.Time`, hasilnya error karena tipe datanya tidak cocok — Go tidak tahu cara mengubah potongan byte mentah menjadi objek waktu secara otomatis.
- Untuk pertanyaan 4: `MaxIdleConns` itu jumlah koneksi yang **tetap terbuka meski tidak sedang dipakai** — siap dipakai kapan saja tanpa overhead membuat koneksi baru. Tapi menyimpan terlalu banyak koneksi idle juga boros resource (memori, file descriptor). `MaxOpenConns` itu batas **total** koneksi (idle + aktif) — kalau semua koneksi sedang dipakai dan sudah mencapai batas, request berikutnya harus **menunggu** sampai ada koneksi yang selesai dan dikembalikan ke pool.

---

### Cara Menguji Hasil Latihanmu

Jalankan tiap latihan dengan `go test -run TestNamaFungsimu -v` untuk melihat output-nya. Khusus untuk latihan yang melibatkan transaksi (Latihan 7 dan 9), pastikan kamu **cek data di database langsung** (lewat MySQL client) setelah test untuk membuktikan Commit benar-benar menyimpan data dan Rollback benar-benar membatalkannya — jangan cuma percaya output di terminal.

**Urutan belajar yang disarankan:** Latihan 1–5 dulu (fondasi), lalu 6–7 (efisiensi & konsistensi), lalu 8–9 (arsitektur & kasus kompleks), terakhir 10 (pemahaman mendalam).
