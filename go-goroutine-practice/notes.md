# Goroutine Notes

## Introduction to Goroutine

Goroutine adalah unit pekerjaan yang dijalankan secara concurrent oleh Go runtime. Contoh dalam backend:

- Mengirim email notifikasi.
- Memanggil beberapa API Eksternal.
- Memproses pekerjaan di background
- Menangani koneksi dari banyak client.
  Dengan Goroutine, semuanya bisa dijalankan secara bersamaan.

Goroutine dikelola oleh Go runtime, sedangkan thread OS dikelola oleh sistem operasi

Concurrency adalah kemampuan program mengatur beberapa pekerjaan agar dapat maju dengan berganti-ganti giliran, termasuk ketika suatu pekerjaan sedang menunggu.

Paralellism adalah ketika beberapa pekerjaan benar-benar berjalan pada waktu yang sama, misalnya pada beberapa CPU core.

- Goroutine: unit pekerjaan yang dijalankan secara concurrent oleh Go runtime.
- Thread OS: jalur eksekusi yang dikelola sistem operasi.
- Go runtime mengatur goroutine pada thread OS yang tersedia.
- Cuncurrency: beberapa pekerjaan maju dengan berganti-ganti giliran.
- Parallelism: beberapa pekerjaan benar-benar berjalan pada waktu yang sama.
- Concurrency tidak menjamin parallelism

Kata kunci `go` menjalankan pemanggilan fungsi sebagai goroutine baru, tetapi tidak otomatis membuat main menunggun goroutine tersebut selesai.

- `function()` menjalankan fungsi dan menunggu sampai fungsi selesai.
- `go function()` menjalankan pemanggilan fungsi sebagai goroutine baru.
- `go` tidak otomatis menunggu goroutine selesai.
- Ketika `main` berakhir, program berhenti meskipun goroutine lain belum selesai.
- `time.Sleep` menunggu durasi waktu, bukan menjamin pekerjaan selesai.

`sync.WaitGroup` adalah alat untuk menunggu sekelompok goroutine menyelesaikan pekerjaannya.

- `WaitGroup` menunggu sekelompok goroutine selesai.
- `Add(n)` menambah penghitung pekerjaan sebanyak n.
- `Done()` mengurangi penghitung sebanyak satu.
- `Wait()` menunggu sampai penghitung mencapai nol.
- Gunakan defer `defer wg.Done()` di awal fungsi goroutine.
- Panggil `Add()` sebelum menjalankan goroutine yang ditunggu.

- `make(chan int)` membuat unbuffered channel.
- `make(chan int, n)` membuat buffered channel dengan kapasitas n.
- `ch <- value` mengirim nilai; `<-ch` menerima nilai.
- Unbuffered channel membutuhkan pengirim dan penerima yang siap berkomunikasi.
- Buffered channel bisa menampung nilai sampai kapasitasnya penuh.
- Operasi channel dapat memblokir goroutine dan menyebabkan deadlock jika tidak ada operasi yang menyelesaikan penantian.

- `chan int` Dapat mengirim dan menerima int
- `chan<- int` Hanya dapat mengirim int
- `<-chan int` Hanya dapat menerima int
- `close(ch)` menandakan tidak ada lagi data yang akan dikirim
- Jangan mengirim ke channel yang sudah ditutup atau menutupnya dua kali.
- `range ch` berhenti setelah channel ditutup dan semua nilai yang tersisa sudah diterima.

- `select` menunggu beberapa operasi channel dan menjalankan satu case yang siap.
- `default` dijalankan jika tidak ada operasi channel yang siap; tanpa `default`, `select` bisa menunggu.
- `time.After` memberikan sinyal setelah durasi tertentu, tetapi tidak membatalkan goroutine lain.
- `ctx.Done()` memberi sinyal bahwa contet dibatalkan atau deadline tercapai.
- `cancel()` meminta pekerjaan berhenti; goroutine harus memeriksa dan merespons sinyal tersebut.
- Gunakan `defer cancel()` setelah membuat context dengan `WithCancel` atau `WithTimeout`

- Race condition adalah masalah ketika hasil bergantung pada urutan operasi yang saling berinteraksi.
- Data race terjadi ketika akses memori yang berkonflik tidak disinkronkan dengan benar.
- `counter++` bukan operasi yang ottomatis aman untuk banyak goroutine.
- `sync.Mutex` menggunakan `Lock()` dan `Unlock()` untuk melindungi bagian kritis.
- `WaitGroup` menunggu penyelesaian goroutine; `Mutex` melindungi akses data bersama.
- `go run -race` dan `go test -race ./...` membantu menemukan data race yang terjadi saat eksekusi.

`sync.Mutex`

- `Lock()` -> mengambil akses ekslusif.
- `Unlock()` -> melepaskan akses eksklusif.

`sync.RWMutex`

- `RLock()` -> mengambil akses baca bersama.
- `RUnlock()` -> melepaskan akses baca.
- `Lock()` -> mengambil akses tulis eksklusif.
- `Unlock()` -> melepaskan akses eksklusif
  Aturan utama: gunakan `RLock()` hanya jika bagian kode benar-benar membaca data yang dilindungi, dan gunakan `Lock()` jika bagian kode mengubahnya.

Fan-out
Satu sumber pekerjaan membagikan tugas kepada beberapa goroutine agar bisa diproses secara bersamaan. contoh: membagi 100 pekerjaan kepada 3 worker

Fan-in
Menggabungkan hasil dari beberapa goroutine ke satu channel atau satu tempat pengumpulan hasil. contoh: mengumpulkan hasil pemeriksaan stok dari beberapa worker ke satu daftar hasil.

Worker Pool

- Banyak pekerjaan, jumlah worker dibatasi.
- Worker mengambil pekerjaan dari channel.
- Cocok untuk memproses banyak tugas dengan batas konkurensi.

Pipeline

- Menghubungkan beberapa tahap pemrosesan melalui channel.

Peran yang perlu diingat

- Channel: mengirim dan menerima pekerjaan atau hasil.
- `close(ch)` menandakan tidak ada data baru yang akan dikirim.
- `WaitGroup` menunggu goroutine selesai.

Goroutine leak: Goroutine tertahan dan tidak dapat menyelesaikan pekerjaan
context.Context: menyampaikan sinyal pembatalan dan deadline
sync.WaitGroup: menunggu goroutine selesai
errgroup: Menunggu sekumpulan fungsi sekaligus menangani error
worker pool: membatasi jumlah worker yang memproses pekerjaan
go test -race ./... membantu mendeteksi data race

3 pertanyaan sebelum menjalankan goroutine:

1. siapa yane menunggunya selesai?
2. bagaimana ia berhenti jika tidak diperlukan lagi?
3. bagaimana error-nya diketahui oleh pemanggil?
