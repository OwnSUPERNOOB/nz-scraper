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

// Find product cards
products := doc.Find("[data-testid='product-card']")
fmt.Printf("Found %d product cards\n\n", products.Length())

// Examine first product in detail
products.First().Find("*").Each(func(i int, s *goquery.Selection) {
classes, _ := s.Attr("class")
testid, _ := s.Attr("data-testid")
text := strings.TrimSpace(s.Text())

// Only show elements with classes or test IDs
if (classes != "" || testid != "") && len(text) > 0 && len(text) < 100 {
fmt.Printf("[%s] class='%s' data-testid='%s': %s\n", 
goquery.NodeName(s), classes, testid, text[:min(50, len(text))])
}
})
}

func min(a, b int) int {
if a < b {
return a
}
return b
}
