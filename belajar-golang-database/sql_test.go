package belajargolangdatabase

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"testing"
	"time"
)

// memasukan data ke database
// TestExecContex adalah fungsi untuk menguji eksekusi query dengan context
func TestExecContex(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	query := "INSERT INTO customer(id, name, email, balance, ratting, birth_date, married) VALUES(2, 'Maria', 'maria@mail.com', 10000, 4.5, '198-05-01',TRUE)"
	ctx := context.Background()
	_, err := db.ExecContext(ctx, query)
	if err != nil {
		panic(err)
	}
	fmt.Println("success insert data!")
}

func TestUpdateContex(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	query := "UPDATE customer SET name = 'Joe', email = 'joe@gmail.com' WHERE id = 2"
	ctx := context.Background()
	_, err := db.ExecContext(ctx, query)
	if err != nil {
		panic(err)
	}
	fmt.Println("success insert data!")
}

func TestDeleteContex(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	query := "DELETE FROM customer WHERE id = 2"
	ctx := context.Background()
	_, err := db.ExecContext(ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("success delete data!")
}

// memanggil data

func TestQuerySql(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	ctx := context.Background()
	query := "SELECT id, name, email, balance, ratting, birth_date, married, create_at FROM customer"
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, name string
		var email sql.NullString // sql.NullString digunakan untuk menangani nilai NULL pada kolom yg boleh kosong
		var balance int32
		var ratting float64
		var birthDate sql.NullTime // sql.NullTime digunakan untuk menangani nilai NULL pada kolom tanggal
		var createAt time.Time
		var married bool

		err := rows.Scan(&id, &name, &email, &balance, &ratting, &birthDate, &married, &createAt)
		if err != nil {
			panic(err)
		}
		// fmt.Println("ID:", id, "Name:", name, "Email:", email,
		// 	"Balance:", balance, "Ratting:", ratting, "Birth Date:", birthDate,
		// 	"Married:", married, "Create At:", createAt)
		fmt.Println("========================================")
		fmt.Println("Id:", id)
		fmt.Println("Name:", name)
		if email.Valid {
			fmt.Println("Email:", email.String)
		}
		fmt.Println("Balance:", balance)
		fmt.Println("Ratting:", ratting)
		fmt.Println("Birth Date:", birthDate)
		if birthDate.Valid {
			fmt.Println("Birth Date:", birthDate.Time)
		}
		fmt.Println("Married:", married)
		fmt.Println("Create At:", createAt)
	}
}

func TestSqlInjection(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	ctx := context.Background()
	username := "salah';#" // Contoh username yang rentan terhadap SQL Injection
	password := "admin"

	//query := "SELECT username FROM user WHERE username = '" + username + "' AND password = '" + password + "' LIMIT 1"// Ini rentan terhadap SQL Injection
	query := "SELECT username FROM user WHERE username = ? AND password = ? LIMIT 1"
	rows, err := db.QueryContext(ctx, query, username, password)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() {
		var username string
		err := rows.Scan(&username)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println("sukses login", username)
	} else {
		fmt.Println("gagal login")
	}
}

// auto increment
func TestAutoIncrement(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	ctx := context.Background()
	email := "johan@gmail.com"
	comment := "Ini adalah komentas"
	query := "INSERT INTO comments(email, comment) VALUES(?,?)"
	result, err := db.ExecContext(ctx, query, email, comment)
	if err != nil {
		panic(err)
	}
	inserid, err := result.LastInsertId()
	if err != nil {
		panic(err)
	}
	fmt.Println("Berhasil menambahkan komentar dengan id:", inserid, "dan komentar:", comment)
}

// func TestSlectData(t *testing.T) {
// 	db := GetConnection()
// 	defer db.Close()
// 	ctx := context.Background()
// 	query := "SELECT id, email, comment FROM comments "
// }

// prearepared statement
func TestPreparedStatement(t *testing.T) {
	db := GetConnection()       // buat koneksi ke database
	defer db.Close()            // memastikan bahwa koneksi database akan ditutup setelah fungsi selesai, bahkan jika terjadi error.
	ctx := context.Background() //
	query := "INSERT INTO comments(email, comment) VALUES(?,?)"
	stmt, err := db.PrepareContext(ctx, query) //mempersiapkan statement SQL dengan ctx.
	if err != nil {                            // Jika error saat persiapan, maka akan panic (keluar dari program dengan error).
		panic(err)
	}
	defer stmt.Close() // akan menutup statement saat fungsi selesai.

	// Melakukan Insert Berulang (Loop 10x)

	for i := 0; i < 10; i++ {
		// dibuat dinamis berdasarkan variable i.
		email := "eko" + strconv.Itoa(i) + "@gmail.com"
		comment := "ini komen ke " + strconv.Itoa(i)
		//-------//
		result, err := stmt.ExecContext(ctx, email, comment) // menjalankan query SQL menggunakan parameter email dan comment.
		if err != nil {                                      //Jika error saat persiapan, maka akan panic (keluar dari program dengan error).
			panic(err)
		}
		lasinsert, _ := result.LastInsertId()  // digunakan untuk mendapatkan ID dari comment yang baru di-insert.
		fmt.Println("Comment Id: ", lasinsert) // ID tersebut dicetak ke layar.
	}
}

func TestTransction(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	ctx := context.Background()
	transaksi, err := db.Begin() // memulai transaksi baru
	if err != nil {
		panic(err)
	}
	// melakukan transaksi
	query := "INSERT INTO comments(email, comment) VALUES (?,?)"
	stmt, err := db.PrepareContext(ctx, query)
	if err != nil {
		panic(err)
	}
	for i := 0; i < 10; i++ {
		email := "jonatan" + strconv.Itoa(i) + "@gmail.com"
		comment := "ini komentar ke " + strconv.Itoa(i)
		_, err := stmt.ExecContext(ctx, email, comment)
		if err != nil {
			panic(err)
		}
	}
	transaksi.Commit() // menyimpan perubahan ke database
	// transaksi.Rollback() // membatalkan perubahan jika terjadi error
	fmt.Println("Berhasil melakukan transaksi")
}
