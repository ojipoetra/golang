package interfaces

import "math"

type Hitung interface {
	Luas() float64
	Keliling() float64
}

type Lingkaran struct {
	Diameter float64
}

type Persegi struct {
	Sisi float64
}

func (l Lingkaran) JariJari() float64 { // jarijari tidak ada di interface
	return l.Diameter / 2
}
func (l Lingkaran) Luas() float64 {
	return math.Pi * math.Pow(l.JariJari(), 2)
}

func (l Lingkaran) Keliling() float64 {
	return math.Pi * l.Diameter
}

func (p Persegi) Luas() float64 {
	return math.Pow(p.Sisi, 2)
}

func (p Persegi) Keliling() float64 {
	return p.Sisi * 4
}

/*
Embedded Interface

Interface bisa di-embed ke interface lain, sama seperti struct.
Cara penerapannya juga sama, cukup dengan menuliskan nama interface
yang ingin di-embed ke dalam body interface tujuan.

Pada contoh berikut, disiapkan interface bernama hitung2d dan hitung3d.
Kedua interface tersebut kemudian di-embed ke interface baru bernama hitung
*/

type Htung2d interface {
	Luas() float64
	Keliling() float64
}

type Hitung3d interface {
	Volume() float64
}

type HitungPersegi interface {
	Htung2d
	Hitung3d
}

type Kubus struct {
	Sisi float64
}

func (k *Kubus) Volume() float64 {
	return math.Pow(k.Sisi, 3)
}

func (k *Kubus) Luas() float64 {
	return math.Pow(k.Sisi, 2) * 6
}

func (k *Kubus) Keliling() float64 {
	return k.Sisi * 12
}
