package seeders

import (
	"flicknfit_backend/models"

	"gorm.io/gorm"
)

func SeedSupportTopics(db *gorm.DB) error {
	topics := []models.SupportTopic{
		{
			Title:   "Topik yang Sering dicari",
			Content: "Temukan jawaban untuk pertanyaan yang paling sering diajukan oleh pengguna FlicknFit. Topik ini mencakup informasi dasar tentang aplikasi, fitur-fitur utama, dan cara memulai penggunaan FlicknFit.",
			Icon:    "search",
			Order:   1,
			IsActive: true,
		},
		{
			Title:   "Akun",
			Content: "Informasi lengkap tentang pengelolaan akun FlicknFit Anda. Pelajari cara membuat akun, login, mengubah profil, mengatur preferensi, dan mengelola keamanan akun Anda. Termasuk panduan untuk reset password dan verifikasi email.",
			Icon:    "person",
			Order:   2,
			IsActive: true,
		},
		{
			Title:   "Keamanan",
			Content: "Kami mengutamakan keamanan dan privasi data Anda. Pelajari bagaimana kami melindungi informasi pribadi Anda, enkripsi yang kami gunakan, dan langkah-langkah yang dapat Anda ambil untuk menjaga keamanan akun Anda. Informasi tentang kebijakan privasi dan perlindungan data juga tersedia.",
			Icon:    "shield",
			Order:   3,
			IsActive: true,
		},
		{
			Title:   "Masalah Aplikasi",
			Content: "Solusi untuk masalah teknis yang mungkin Anda temui saat menggunakan FlicknFit. Temukan panduan untuk mengatasi masalah login, error saat scanning, masalah koneksi, dan troubleshooting umum lainnya. Jika masalah berlanjut, hubungi tim support kami.",
			Icon:    "bug_report",
			Order:   4,
			IsActive: true,
		},
		{
			Title:   "Fitur Scan",
			Content: "Panduan lengkap untuk menggunakan fitur Scan Wajah dan Scan Tubuh FlicknFit. Pelajari cara mengambil foto yang baik, memahami hasil analisis, dan memaksimalkan rekomendasi yang Anda dapatkan. Tips dan trik untuk hasil scanning yang lebih akurat juga tersedia.",
			Icon:    "camera_alt",
			Order:   5,
			IsActive: true,
		},
		{
			Title:   "Tentang FlicknFit",
			Content: "Informasi tentang FlicknFit sebagai platform fashion discovery. Pelajari tentang visi dan misi kami, tim di balik FlicknFit, dan bagaimana kami bekerja sama dengan brand lokal dan UMKM fashion. Temukan juga informasi tentang kemitraan dan peluang kerjasama.",
			Icon:    "info",
			Order:   6,
			IsActive: true,
		},
	}
	for _, topic := range topics {
		if err := db.Where(models.SupportTopic{Title: topic.Title}).FirstOrCreate(&topic).Error; err != nil {
			return err
		}
	}
	return nil
}