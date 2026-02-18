package main

import "math/rand"

// Difficulty represents the typing difficulty level
type Difficulty int

const (
	Easy   Difficulty = iota // Simple short words
	Medium                   // Longer words, simple sentences
	Hard                     // Complex sentences with punctuation and numbers
)

// String returns the display name of the difficulty
func (d Difficulty) String() string {
	switch d {
	case Easy:
		return "Easy"
	case Medium:
		return "Medium"
	case Hard:
		return "Hard"
	default:
		return "Unknown"
	}
}

// easyParagraphs contains simple short-word typing prompts
var easyParagraphs = []string{
	"the cat sat on the mat and had a nap",
	"big red fox ran far and got the hen",
	"the dog and the cat ran to the old barn",
	"she had a cup of hot tea and a bun",
	"the sun was hot and the day was long",
	"a fat frog sat on a big wet log",
	"the bird can fly and the fish can swim",
	"my pen is on the old oak desk",
	"we ate pie and drank milk for lunch",
	"the pup dug a big hole in the yard",
}

// mediumParagraphs contains medium difficulty prompts
var mediumParagraphs = []string{
	"Learning to type quickly is a valuable skill that helps people become more productive in their daily work.",
	"Practice makes perfect when it comes to improving your typing speed and accuracy over time.",
	"The quick brown fox jumps over the lazy dog near the edge of the forest every single morning.",
	"Technology has changed the way we communicate and interact with each other across the globe.",
	"Reading books regularly can help expand your vocabulary and improve your overall writing ability.",
	"The mountain trail was steep and challenging but the view from the top was absolutely breathtaking.",
	"She carefully placed the flowers in the vase and arranged them near the window for sunlight.",
	"Good sleep habits and regular exercise are two key factors in maintaining a healthy lifestyle.",
	"The team worked together through the night to finish the project before the deadline arrived.",
	"Cooking at home saves money and allows you to control exactly what ingredients go into your meals.",
}

// hardParagraphs contains complex prompts with punctuation and numbers
var hardParagraphs = []string{
	"In 2024, approximately 4.9 billion people used the internet — that's 61% of the world's population!",
	"The temperature dropped to -12°C overnight; roads were icy, and 3 accidents were reported by 7:00 AM.",
	"\"Success is not final, failure is not fatal: it is the courage to continue that counts.\" — Winston Churchill",
	"HTTP/2 supports multiplexing: multiple requests (e.g., GET /api/v1/users?limit=50) over a single TCP connection.",
	"Q3 revenue: $2.4M (+18.7% YoY). EBITDA margin improved to 23.5%, despite a 12% increase in operating costs.",
	"The algorithm runs in O(n log n) time — far better than the naive O(n²) brute-force approach for n > 10,000.",
	"Please R.S.V.P. by Friday, March 15th. Venue: Hall B, 3rd floor. Contact: events@company.org or (555) 867-5309.",
	"She typed: `git commit -m \"fix: resolve #142 — null pointer in auth middleware\"` and pushed to main.",
	"The package (v3.2.1-beta) requires Node.js >= 18.0.0 AND npm >= 9.0; install with: npm install --save-dev.",
	"Warning! 87% of phishing attacks use deceptive URLs — always verify: https://secure.bank.com vs http://bank-secure.com.",
}

// GetParagraph returns a random paragraph for the given difficulty
func GetParagraph(d Difficulty) string {
	switch d {
	case Easy:
		return easyParagraphs[rand.Intn(len(easyParagraphs))]
	case Medium:
		return mediumParagraphs[rand.Intn(len(mediumParagraphs))]
	case Hard:
		return hardParagraphs[rand.Intn(len(hardParagraphs))]
	default:
		return mediumParagraphs[rand.Intn(len(mediumParagraphs))]
	}
}
