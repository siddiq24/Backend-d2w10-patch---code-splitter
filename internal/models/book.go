package models

type Book struct {
	Id          int    `db:"id" json:"id"`
	Judul       string `db:"judul" json:"judul"`
	Penulis     string `db:"penulis" json:"penulis"`
	TahunTerbit int    `db:"tahun_terbit" json:"tahun_terbit"`
	IdKategori  int    `db:"id_kategori" json:"id_kategori"`
	IdRak       int    `db:"id_rak" json:"id_rak"`
}
