# Naskah demo myITS-v2

Buka [PowerPoint](slides.pptx) atau [PDF](slides.pdf), lalu jalankan `go run ./src` dari root repository. Gunakan akun dan passphrase demo dari [README](../README.md). Gunakan nama file yang belum ada jika ekspor akan ditampilkan.

| Waktu | Pembicara | Bagian |
| --- | --- | --- |
| 0:00 sampai 2:45 | Boy | Slide 1 sampai 7. Perkenalkan proyek, fitur tiap peran, dan tabel UC01 sampai UC13. Hubungkan kebutuhan R1 sampai R13 dengan tabel use case. |
| 2:45 sampai 3:45 | Yudhistira | Slide 8 dan 9. Jelaskan kenapa tim memakai Go, memisahkan logika per fitur, dan menyimpan tugas dalam satu proses CLI. |
| 3:45 sampai 5:15 | Yudhistira | Slide 10. Tunjukkan input salah dan perubahan dua kelas di draft FRS. |
| 5:15 sampai 7:00 | Boy dan Yudhistira | Slide 11. Yudhistira menerbitkan tugas sebagai dosen. Boy membuka tugas sebagai mahasiswa di CLI yang sama. |
| 7:00 sampai 8:30 | Boy dan Yudhistira | Slide 12 sampai 15. Tunjukkan hasil tes, alur tiket ke PR, dan satu contoh kontribusi dari masing-masing akun. |

## Slide 10 · Simulasi FRS

1. Login sebagai `Boy`, lalu jalankan perintah berikut.

   ```text
   frs select EF234304 EF234305
   frs plan
   schedule draft
   ```

   Tunjukkan `EF234304-A` pada Senin dan `EF234305-B` pada Selasa.

2. Jalankan `frs select EF234304 UNKNOWN`. CLI menampilkan `Unknown course code: UNKNOWN.` Jalankan `schedule draft` untuk memperlihatkan bahwa dua kelas awal masih tersedia.
3. Jalankan `frs close EF234304-A`, lalu `schedule draft`. Gunakan tabel pada slide untuk membandingkan kedua hasil. Draft baru memuat `EF234305-A` pada Senin dan `EF234304-B` pada Selasa.
4. Jika waktu cukup, jalankan `frs export schedule.txt`. Jalankan `logout` untuk menyerahkan terminal ke bagian Classroom.

## Slide 11 · Classroom lintas peran

1. Login sebagai `Yudhistira` dan jalankan `classroom`. Tunjukkan bahwa baris `Demo authenticator code` berada tepat di atas `Code:`. Masukkan angka yang tampil saat itu, termasuk nol di depan jika ada.
2. Tunjukkan mata kuliah `EF234307` pada tampilan dosen, lalu terbitkan tugas.

   ```text
   classroom publish EF234307 2026-12-16 Review a pull request
   ```

3. Setelah konfirmasi `Published Review a pull request`, jalankan `logout`. Boy mengambil alih CLI, login sebagai `Boy`, dan menjalankan `classroom` lagi. Masukkan kode untuk sesi Boy.
4. Tunjukkan `Review a pull request`, tanggal 16 Desember, di bawah tugas bawaan `Read the sprint plan` yang bertanggal 14 Desember. Jelaskan bahwa keduanya terlihat karena akun Boy terdaftar di `EF234307`.

Jika verifikasi dibatalkan, buka `classroom` lagi. Jika proses CLI ditutup, jalankan ulang bagian dosen agar tugas ditambahkan kembali ke dalam memori proses yang baru.

## Slide 15 · Telusuri kebutuhan ke kode dan tes

| Pembicara | Kebutuhan dan use case | Implementasi | Bukti tes |
| --- | --- | --- | --- |
| Boy | [R12](02_requirements.md#functional-requirements) dan [UC12](03_use_case/use_cases.md#uc12-verify-classroom-access) | [`promptClassroomCode`](../src/classroom.go) menampilkan kode di atas prompt dan mengulangi challenge saat input salah. | S2-T13 di [catatan pengujian](05_testing.md) dan [`TestRunClassroomVerifiesEachSignedInSession`](../src/classroom_test.go). |
| Yudhistira | [R4](02_requirements.md#functional-requirements) dan [UC04](03_use_case/use_cases.md#uc04-simulate-a-section-closing-or-reopening) | [`setSectionAvailability`](../src/availability.go) memperbarui status kelas dan memanggil `replanDraft`. | S2-T04 di [catatan pengujian](05_testing.md) dan [`TestRunCloseReopenFlow`](../src/availability_test.go). |

## Catatan latihan

Pada 13 Desember 2026 WIB, latihan teknis dari clone bersih memverifikasi urutan demo FRS, penolakan kode mata kuliah yang tidak dikenal, penghitungan ulang draft, serta publikasi dan penampilan tugas setelah berganti peran. Pembagian presentasi dan latihan bersama kedua anggota masih perlu dijalankan oleh tim.
