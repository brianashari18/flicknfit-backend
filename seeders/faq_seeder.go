package seeders

import (
	"flicknfit_backend/models"

	"gorm.io/gorm"
)

func SeedFAQs(db *gorm.DB) error {
	faqs := []models.FAQ{
		{
			Question: "Apa itu FlicknFit?",
			Answer:   "FlicknFit adalah aplikasi fashion discovery yang menggunakan teknologi AI untuk memberikan rekomendasi pakaian berdasarkan analisis wajah dan tubuh Anda. Aplikasi ini membantu Anda menemukan gaya yang paling cocok dengan karakteristik fisik dan preferensi pribadi Anda.",
			Order:    1,
			IsActive: true,
		},
		{
			Question: "Bagaimana cara kerja fitur Scan Wajah dan Tubuh?",
			Answer:   "Fitur Scan Wajah dan Tubuh menggunakan teknologi AI untuk menganalisis karakteristik fisik Anda. Cukup upload foto wajah atau tubuh Anda, dan sistem kami akan mendeteksi warna kulit, bentuk wajah, dan proporsi tubuh untuk memberikan rekomendasi pakaian yang paling sesuai.",
			Order:    2,
			IsActive: true,
		},
		{
			Question: "Apa itu rekomendasi berdasarkan 'cutting based'?",
			Answer:   "Rekomendasi 'cutting based' adalah pendekatan kami dalam menyarankan pakaian berdasarkan potongan dan siluet yang paling cocok dengan bentuk tubuh Anda. Ini memastikan bahwa setiap rekomendasi tidak hanya estetis, tetapi juga nyaman dan memperlihatkan kelebihan tubuh Anda.",
			Order:    3,
			IsActive: true,
		},
		{
			Question: "Apa saja kategori style yang tersedia di aplikasi ini?",
			Answer:   "FlicknFit menyediakan berbagai kategori style termasuk Casual, Formal, Sporty, Vintage, Minimalist, Bohemian, Streetwear, dan banyak lagi. Setiap kategori dikurasi dengan pilihan pakaian dari berbagai brand lokal dan internasional.",
			Order:    4,
			IsActive: true,
		},
		{
			Question: "Apa saya bisa menyimpan rekomendasi pakaian favorit saya?",
			Answer:   "Ya, Anda bisa menyimpan rekomendasi pakaian favorit Anda menggunakan fitur 'Saved Items'. Pakaian yang disimpan akan tersimpan di akun Anda dan dapat diakses kapan saja untuk referensi atau pembelian di kemudian hari.",
			Order:    5,
			IsActive: true,
		},
		{
			Question: "Bagaimana FlicknFit membantu UMKM fashion?",
			Answer:   "FlicknFit menyediakan platform untuk UMKM fashion lokal untuk memamerkan produk mereka kepada audiens yang lebih luas. Melalui fitur rekomendasi AI, produk UMKM dapat ditemukan oleh pengguna yang sesuai dengan preferensi mereka, meningkatkan visibilitas dan penjualan.",
			Order:    6,
			IsActive: true,
		},
		{
			Question: "Apakah data saya aman?",
			Answer:   "Keamanan data Anda adalah prioritas utama kami. FlicknFit menggunakan enkripsi standar industri untuk melindungi semua data pribadi dan foto yang Anda upload. Data Anda hanya digunakan untuk memberikan rekomendasi yang lebih baik dan tidak akan dibagikan kepada pihak ketiga tanpa persetujuan Anda.",
			Order:    7,
			IsActive: true,
		},
		{
			Question: "Apakah saya bisa membeli langsung dari aplikasi?",
			Answer:   "FlicknFit adalah platform discovery yang menghubungkan Anda dengan berbagai brand dan toko. Anda dapat melihat detail produk dan diarahkan ke website resmi brand atau marketplace untuk melakukan pembelian. Ini memastikan Anda mendapatkan harga terbaik dan pengalaman belanja yang aman.",
			Order:    8,
			IsActive: true,
		},
	}
	for _, faq := range faqs {
		if err := db.Where(models.FAQ{Question: faq.Question}).FirstOrCreate(&faq).Error; err != nil {
			return err
		}
	}
	return nil
}