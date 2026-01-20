# Yavuzlar Web Scraper 🕷️

Go (Golang) dili ve `Colly` kütüphanesi kullanılarak geliştirilmiş, komut satırı üzerinden çalışan (CLI) bir veri kazıma (web scraping) aracı.

![Program Ekran Görüntüsü](screenshot.png)

## Özellikler

* **Dinamik Filtreleme:** İsteğe bağlı olarak tarih (`-date`) veya içerik (`-description`) kısımlarını filtreleyebilirsiniz.
* **Renkli Arayüz:** `fatih/color` paketi ile okunaklı ve renkli terminal çıktısı sunar.
* **Dosya Kaydı:** Çekilen verileri otomatik olarak kaynak ismine göre `.txt` dosyasına kaydeder.
* **CLI Flag Desteği:** Komut satırı argümanları ile kolay kontrol.

## Kullanılan Teknolojiler

* [Go](https://golang.org/) - Programlama Dili
* [Colly](http://go-colly.org/) - Scraping Framework'ü
* [Fatih/Color](https://github.com/fatih/color) - Terminal Renklendirme

## Kurulum

Projeyi bilgisayarınıza indirdikten sonra gerekli paketleri yüklemek için terminalde şu komutu çalıştırın:

```bash
go mod tidy
```

## Kullanım 
# 1.Haberleri Çek
```bash
go run main.go -1
```

# 2.Haberleri Çek
```bash
go run main.go -2
```

# 3.Haberlerini Çek
```bash
go run main.go -3
```

# Yardım Menüsünü Göster
```bash
go run main.go -h
```

## Filtreleme Örneği 
```bash
go run main.go -1 -date -description
```
