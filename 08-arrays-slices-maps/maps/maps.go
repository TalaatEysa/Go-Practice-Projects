package maps

import "fmt"

type Product struct {
	id    string
	title string
	price float64
}

func main() {
	websites := map[string]string{
		"google":              "https://google.com",
		"amazon web services": "https://aws.com",
		"linkedin":              "https://linkedin.com",
	}
	fmt.Println(websites)
	fmt.Println(websites["amazon web services"])
	websites["twitter"] = "https://twitter.com"
	fmt.Println(websites)
	delete(websites, "linkedin")
	fmt.Println(websites)

}
