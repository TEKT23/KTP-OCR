package models

import (
	"time"
)

type Biodata struct {
	ID           uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Salutation   string    `json:"salutation" gorm:"type:enum('Tuan','Nyonya');not null"`
	Nama         string    `json:"nama" gorm:"type:varchar(255);not null"`
	TempatLahir  string    `json:"tempat_lahir" gorm:"type:varchar(100)"`
	TanggalLahir string    `json:"tanggal_lahir" gorm:"type:date"`
	NIK          string    `json:"nik" gorm:"type:varchar(20);uniqueIndex"`
	Alamat       string    `json:"alamat" gorm:"type:text"`
	Kecamatan    string    `json:"kecamatan" gorm:"type:varchar(100)"`
	KotaKab      string    `json:"kota_kab" gorm:"type:varchar(100)"`
	TipeKota     string    `json:"tipe_kota" gorm:"type:enum('Kota','Kabupaten')"`
	Provinsi     string    `json:"provinsi" gorm:"type:varchar(100)"`
	Posisi       string    `json:"posisi" gorm:"type:enum('Pengurus','Pengawas','Pembina');not null"`
	FotoKTP      string    `json:"foto_ktp" gorm:"type:varchar(255)"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Biodata) TableName() string {
	return "biodatas"
}

// APIResponse is the standard JSON envelope for all API responses
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
}

// PaginatedResponse wraps paginated data
type PaginatedResponse struct {
	Items      interface{} `json:"items"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalPages int         `json:"total_pages"`
}
