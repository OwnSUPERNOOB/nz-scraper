package main

import (
"fmt"
"log"
"os"
"strings"

"github.com/PuerkitoBio/goquery"
)

func main() {
file, err := os.Open("/tmp/paknsave_rod_test.html")
if err != nil {
log.Fatal(err)
}
defer file.Close()

doc, err := goquery.NewDocumentFromReader(file)
if err != nil {
log.Fatal(err)
}

// Find ALL product card elements
doc.Find("div[data-testid='product-card']").Each(func(i int, s *goquery.Selection) {
if i < 3 { // First 3 products
fmt.Printf("\n=== Product %d ===\n", i+1)
fmt.Printf("HTML snippet:\n%s\n", s.Text()[:200]) // First 200 chars

// Look for price elements within this card
s.Find("[class*='price'], [class*='Price']").Each(func(j int, price *goquery.Selection) {
fmt.Printf("Price element %d: %s\n", j, price.Text())
})
}
})
}
