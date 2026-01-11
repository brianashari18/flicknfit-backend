package seeders

import (
	"flicknfit_backend/models"

	"gorm.io/gorm"
)

func SeedPrivacySections(db *gorm.DB) error {
	sections := []models.PrivacySection{
		{
			Title: "Informasi yang Kami Kumpulkan",
			Content: "FlicknFit mengumpulkan informasi yang Anda berikan secara langsung, termasuk:\n" +
				"- Informasi akun: nama, email, nomor telepon, dan foto profil\n" +
				"- Informasi fisik: foto wajah dan tubuh untuk analisis AI\n" +
				"- Preferensi fashion: kategori style yang Anda sukai\n" +
				"- Data penggunaan: bagaimana Anda menggunakan aplikasi\n" +
				"- Informasi perangkat: jenis perangkat dan sistem operasi yang digunakan",
			Order:   1,
			IsActive: true,
		},
		{
			Title: "Cara Kami Menggunakan Informasi Anda",
			Content: "Kami menggunakan informasi yang dikumpulkan untuk:\n" +
				"- Memberikan rekomendasi fashion yang dipersonalisasi\n" +
				"- Meningkatkan akurasi fitur AI scanning\n" +
				"- Mengoperasikan dan mengembangkan layanan kami\n" +
				"- Mengirimkan notifikasi dan update penting\n" +
				"- Menganalisis tren penggunaan untuk meningkatkan pengalaman pengguna\n" +
				"- Mencegah aktivitas yang melanggar kebijakan kami",
			Order:   2,
			IsActive: true,
		},
		{
			Title: "Pembagian Informasi",
			Content: "Kami tidak menjual informasi pribadi Anda kepada pihak ketiga. Kami mungkin membagikan informasi dalam situasi berikut:\n" +
				"- Dengan persetujuan Anda yang eksplisit\n" +
				"- Untuk menyediakan layanan yang Anda minta\n" +
				"- Untuk mematuhi kewajiban hukum\n" +
				"- Untuk melindungi hak, properti, atau keselamatan kami atau pengguna lain\n" +
				"- Dengan penyedia layanan tepercaya yang membantu kami mengoperasikan aplikasi",
			Order:   3,
			IsActive: true,
		},
		{
			Title: "Keamanan Data",
			Content: "Kami menerapkan langkah-langkah keamanan yang ketat untuk melindungi informasi Anda:\n" +
				"- Enkripsi data saat transit dan saat disimpan\n" +
				"- Akses terbatas untuk informasi sensitif\n" +
				"- Audit keamanan berkala\n" +
				"- Protokol autentikasi yang kuat\n" +
				"- Pemantauan aktivitas yang mencurigakan\n" +
				"- Namun, tidak ada metode transmisi internet yang 100% aman",
			Order:   4,
			IsActive: true,
		},
		{
			Title: "Hak Anda",
			Content: "Anda memiliki hak atas informasi pribadi Anda:\n" +
				"- Akses: Anda dapat meminta salinan data pribadi Anda\n" +
				"- Koreksi: Anda dapat memperbarui informasi yang tidak akurat\n" +
				"- Penghapusan: Anda dapat meminta penghapusan akun dan data Anda\n" +
				"- Pembatasan: Anda dapat membatasi cara kami menggunakan informasi Anda\n" +
				"- Portabilitas: Anda dapat meminta transfer data Anda\n" +
				"- Penolakan: Anda dapat menolak pemrosesan data tertentu\n" +
				"- Untuk menggunakan hak ini, hubungi kami melalui fitur support di aplikasi",
			Order:   5,
			IsActive: true,
		},
	}
	for _, section := range sections {
		if err := db.Where(models.PrivacySection{Title: section.Title}).FirstOrCreate(&section).Error; err != nil {
			return err
		}
	}
	return nil
}