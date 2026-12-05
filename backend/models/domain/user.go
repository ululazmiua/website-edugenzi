package domain

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        int64          `gorm:"primaryKey;column:id;autoIncrement;<-:create"`
	Name      string         `gorm:"column:name;not null"`
	Email     string         `gorm:"column:email;unique;not null"`
	Password  string         `gorm:"column:password;not null"`
	Role      string         `gorm:"column:role;not null"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime;<-:create"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoCreateTime:milli;autoUpdateTime;<-:update"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;null"`
}


// ! Table Name
// ● Secara default, nama tabel akan menggunakan lower_case dan jamak.
// ● Misal struct User akan menggunakan tabel users
// ● Misal struct OrderDetail akan menggunakan tabel order_details
// ● Namun jika kita ingin menggunakan manual nama tabel nya, kita bisa menggunakan interface
// Tabler, yang mewajibkan membuat method dengan nama TableName()
func (User *User) TabelName() string {
	return "users" // ? ingat ini static func, tidak boleh dinamis, karena hanya akan dipanggil sekali saat aplikasi dijalankan, jadi tidak boleh menggunakan parameter atau variabel yang nilainya bisa berubah-ubah, karena akan menyebabkan ketidakpastian dalam penentuan nama tabel yang digunakan oleh GORM.
}
