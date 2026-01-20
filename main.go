package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/gocolly/colly"
)

type News struct {
	Title    string
	Content  string
	DateTime string
}

func globalScraper(url string, containerTag string, titleTag string, contentTag string, dateTag string, dateFilter bool, descFilter bool) {
	var newsList []News
	visitUrl := url

	c := colly.NewCollector()

	c.OnHTML(containerTag, func(h *colly.HTMLElement) {
		news := News{
			Title:    h.ChildText(titleTag),   // HACKERNEWS TitleTag: "h2.home-title"
			Content:  h.ChildText(contentTag), // HACKERNEWS ContentTag: "div.home-desc"
			DateTime: h.ChildText(dateTag),    // HACKERNEWS DateTag: "span.h-datetime"
		}

		newsList = append(newsList, news)
	})

	c.OnScraped(func(r *colly.Response) {

		if len(newsList) == 0 {
			fmt.Println("Haber bulunamadı, etiketleri kontrol et!")
			return
		}

		var stringBuilder strings.Builder

		for i, n := range newsList {

			stringBuilder.WriteString(fmt.Sprintf("Haber %d:\n", i+1))
			stringBuilder.WriteString(fmt.Sprintf("Başlık: %s\n", n.Title))
			if !descFilter {
				stringBuilder.WriteString(fmt.Sprintf("İçerik: %s\n", n.Content))
			}
			if !dateFilter {
				stringBuilder.WriteString(fmt.Sprintf("Tarih: %s\n", n.DateTime))
			}
			stringBuilder.WriteString("------------------\n")

			if i < 10 {
				color.Yellow("Haber %d:\n", i+1)
				color.Cyan("Başlık:\n")
				fmt.Println(n.Title)

				if !descFilter {
					color.Magenta("İçerik:\n")
					fmt.Println(n.Content)
				}
				if !dateFilter {
					color.Green("Tarih:\n")
					fmt.Println(n.DateTime)
				}
				fmt.Println("------------------")
			}
		}
		fileName := url[8:]
		fileName = strings.ReplaceAll(fileName, "/", "-")
		err := os.WriteFile(fileName+".txt", []byte(stringBuilder.String()), 0644)
		if err != nil {
			fmt.Println("Haber İçerikleri Dosyaya Kaydedilirken Hata Oluştu: ", err)
		} else {
			fmt.Printf("\033[31mVeriler başarıyla '%s' dosyasına kaydedildi!\033[0m", fileName)
		}
	})

	c.Visit(visitUrl)
}

func main() {

	// Renk Tanımlamaları (TrueColor)
	const (
		Green = "\033[38;2;115;205;7m" // #73CD07
		White = "\033[38;2;79;15;88m"  // #FFFFFF
		Reset = "\033[0m"
	)

	// Y-A-V-U-Z-L-A-R (Yeşil)
	yavuzlar := `
     		__     __  _______  __      __  __     __  _______  __          __        _______ 
     		\ \   / / |  ___  | \ \    / / |  |   |  | |____   | |  |        /  \      |  ___  |
      	 	 \ \_/ /  | |   | |  \ \  / /  |  |   |  |     /  /  |  |       / /\ \     | |___| |
       	  	  \   /   | |___| |   \ \/ /   |  |   |  |    /  /   |  |      / /__\ \    |  __  / 
           	   | |    |  ___  |    \  /    |  |___|  |   /  /___ |  |____ /  ____  \   | |  \ \ 
           	   |_|    |_|   |_|     \/     \_________/  /________||_______/__/    \__\  |_|   \_\`

	// W-E-B S-C-R-A-P-E-R (Beyaz)
	webScraper := `
    __      __      __  ________  _______         ______   ______  _______       __       _______  ________  _______ 
    \ \    /  \    / / |  ______| |  ___  \       / _____| / _____||  ___  \     /  \     |  ___  ||  ______| |  ___  \
     \ \  / /\ \  / /  | |______  | |___| |      | (___   | |      | |___| |    / /\ \    | |___| || |______  | |___| |
      \ \/ /  \ \/ /   |  ______| |  __  <        \___ \  | |      |  __  /    / /__\ \   |  _____/|  ______| |  __  / 
       \  /    \  /    | |______  | |___| |       ____) | | |____  | |  \ \   /  ____  \  | |      | |______  | |  \ \ 
        \/      \/     |________| |_______/      |______/  \______||_|   \_\ /__/    \__\ |_|      |________| |_|   \_\`

	// ASCII Çıktısı
	fmt.Println(Green + yavuzlar + Reset)
	fmt.Println(White + webScraper + Reset)

	// Alt satıra normal yazı
	fmt.Printf("\n    \t\t\t\t\t\t%sYAVUZLAR %sWEB SCRAPER%s\n\n", Green, White, Reset)

	// 1. Flag'leri tanımlıyoruz
	site1 := flag.Bool("1", false, "displays the first news site")
	site2 := flag.Bool("2", false, "displays the second news site")
	site3 := flag.Bool("3", false, "displays the third news site")
	exit := flag.Bool("4", false, "Exit Program")
	dateFilter := flag.Bool("date", false, "filters the date part")
	descFilter := flag.Bool("description", false, "filters the description part")

	// 2. Senin istediğin özel Yardım (-h) Menüsü
	flag.Usage = func() {
		fmt.Printf("Usage of %s:\n", os.Args[0])
		fmt.Println(" -1\t\tdisplays the first news site")
		fmt.Println(" -2\t\tdisplays the second news site")
		fmt.Println(" -3\t\tdisplays the third news site")
		fmt.Println(" -4\t\tExit Program")
		fmt.Println(" -date")
		fmt.Println("\t\t\tfilters the date part")
		fmt.Println(" -description")
		fmt.Println("\t\t\tfilters the description part")
	}

	flag.Parse()

	switch {
	case *site1:
		globalScraper("https://thehackernews.com", "div.home-right", "h2.home-title", "div.home-desc", "span.h-datetime", *dateFilter, *descFilter)
	case *site2:
		globalScraper("https://technopat.net", "div.jeg_postblock_content", "h3.jeg_post_title a", "div.jeg_post_excerpt p", "div.jeg_meta_date a", *dateFilter, *descFilter)
	case *site3:
		globalScraper("https://aa.com.tr/tr/bilim-teknoloji", "div.konu-alt-yazi", "a h4", "p", "tarih", *dateFilter, *descFilter)
	case *exit:
		fmt.Println("Programdan Çıkılıyor...")
		os.Exit(0)
	default:
		flag.Usage()
	}

	// İlk başta if ile yapmıştım ama Daha sonradan burada bir seçim işlemi olduğu için  koşulsuz switch kullanmak istedim
	// if *site1 {
	// 	globalScraper("https://thehackernews.com", "div.home-right", "h2.home-title", "div.home-desc", "span.h-datetime", *dateFilter, *descFilter)
	// } else if *site2 {
	// 	globalScraper("https://technopat.net", "div.jeg_postblock_content", "h3.jeg_post_title a", "div.jeg_post_excerpt p", "div.jeg_meta_date a", *dateFilter, *descFilter)
	// } else if *site3 {
	// 	globalScraper("https://teknoblog.com", "div.post-desc-inner", "div.entry-header h3.entry-title a", "div.entry-excerpt", "div.entry-meta div.meta-item a.meta-color span.info-text", *dateFilter, *descFilter)
	// } else if *exit{
	//	fmt.Println("Programdan Çıkılıyor...")
	//	os.Exit(0)
	//} else {
	// 	flag.Usage()
	// }

}
