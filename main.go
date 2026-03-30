package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

// Question represents a single quiz question.
type Question struct {
	Text         string
	Options      []string
	CorrectIndex int
	Explanation  string
	UserAnswer   int
}

// Quiz holds all runtime state.
type Quiz struct {
	Questions []*Question
	Score     int
}

var reader = bufio.NewReader(os.Stdin)

func main() {
	rand.Seed(time.Now().UnixNano())

	clearScreen()
	printBanner()

	fmt.Print("\n  Enter your name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Candidate"
	}

	quiz := newQuiz()

	clearScreen()
	fmt.Printf("\n  Welcome, %s!\n", name)
	fmt.Println("  You will answer 20 multiple-choice algebra questions.")
	fmt.Println("  Type A, B, C, or D and press ENTER for each answer.")
	fmt.Println("\n  Press ENTER to begin...")
	reader.ReadString('\n')

	quiz.run()
	quiz.showResults(name)
}

// newQuiz builds a randomly selected set of 20 questions.
func newQuiz() *Quiz {
	all := buildQuestions()
	rand.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })

	n := 20
	if len(all) < n {
		n = len(all)
	}

	selected := all[:n]
	for _, q := range selected {
		q.UserAnswer = -1
	}

	return &Quiz{Questions: selected}
}

// run presents each question and records the user's answer.
// Feedback (correct / incorrect) is intentionally withheld until showResults.
func (qz *Quiz) run() {
	labels := []string{"A", "B", "C", "D"}

	for i, q := range qz.Questions {
		clearScreen()
		printProgressBar(i+1, len(qz.Questions))
		fmt.Printf("\n  Question %d of %d\n", i+1, len(qz.Questions))
		fmt.Println(strings.Repeat("─", 62))
		fmt.Printf("\n  %s\n\n", q.Text)

		for j, opt := range q.Options {
			fmt.Printf("    [%s]  %s\n", labels[j], opt)
		}

		fmt.Println()
		q.UserAnswer = readAnswer()

		// Tally score silently — feedback shown after all questions.
		if q.UserAnswer == q.CorrectIndex {
			qz.Score++
		}

		fmt.Println("  Answer recorded. Moving to next question...")
		fmt.Println()
	}
}

// showResults prints the score summary and a full answer review.
func (qz *Quiz) showResults(name string) {
	clearScreen()
	printBanner()

	total := len(qz.Questions)
	pct := float64(qz.Score) / float64(total) * 100.0
	grade := getGrade(pct)

	fmt.Println()
	fmt.Println("  ╔══════════════════════════════════════════════════════════╗")
	fmt.Printf("  ║  Candidate : %-46s║\n", pad(name, 46))
	fmt.Println("  ╠══════════════════════════════════════════════════════════╣")
	fmt.Printf("  ║  Score     : %-46s║\n", fmt.Sprintf("%d / %d", qz.Score, total))
	fmt.Printf("  ║  Mark      : %-46s║\n", fmt.Sprintf("%.1f%%", pct))
	fmt.Printf("  ║  Grade     : %-46s║\n", grade)
	fmt.Println("  ╚══════════════════════════════════════════════════════════╝")

	fmt.Println("\n\n  ═══════════════════  ANSWER REVIEW  ═══════════════════")
	fmt.Println("Below is the feedback for each question you answered.")

	labels := []string{"A", "B", "C", "D"}

	for i, q := range qz.Questions {
		correct := q.UserAnswer == q.CorrectIndex
		icon := "✔"
		verdict := "CORRECT"
		if !correct {
			icon = "✘"
			verdict = "INCORRECT"
		}

		fmt.Printf("  %s  Q%02d [%s]: %s\n", icon, i+1, verdict, q.Text)

		userLabel, userText := "?", "(no answer recorded)"
		if q.UserAnswer >= 0 {
			userLabel = labels[q.UserAnswer]
			userText = q.Options[q.UserAnswer]
		}
		correctLabel := labels[q.CorrectIndex]
		correctText := q.Options[q.CorrectIndex]

		if correct {
			fmt.Printf("       Your answer : [%s] %s  ✔\n", userLabel, userText)
		} else {
			fmt.Printf("       Your answer : [%s] %s  ✘\n", userLabel, userText)
			fmt.Printf("       Correct     : [%s] %s\n", correctLabel, correctText)
		}
		fmt.Printf("       Explanation : %s\n\n", q.Explanation)
	}

	fmt.Println("  ════════════════════════════════════════════════════════")
	fmt.Println("\n  Thanks for taking the Algebra Quiz. Keep practising!\n")
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func readAnswer() int {
	validChoices := map[string]int{
		"A": 0, "B": 1, "C": 2, "D": 3,
		"a": 0, "b": 1, "c": 2, "d": 3,
	}
	attempts := 0

	for {
		fmt.Print("  Your answer (A/B/C/D): ")
		raw, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("  ⚠  Error reading input. Please try again.")
			continue
		}

		raw = strings.TrimSpace(raw)
		attempts++

		// Empty input
		if raw == "" {
			fmt.Println("  ⚠  No input detected — please type A, B, C, or D and press ENTER.")
			continue
		}

		// Valid choice
		if idx, ok := validChoices[raw]; ok {
			if attempts > 1 {
				fmt.Printf("  ✔  Input accepted: [%s]\n", strings.ToUpper(raw))
			}
			return idx
		}

		// Numeric input hint
		if raw == "1" || raw == "2" || raw == "3" || raw == "4" {
			fmt.Printf("  ⚠  Wrong choice — please use letters, not numbers. Type A, B, C, or D.\n")
			continue
		}

		// Multi-character or completely wrong input
		if len(raw) > 1 {
			fmt.Printf("  ⚠  Wrong choice \"%s\" — only a single letter A, B, C, or D is accepted.\n", raw)
		} else {
			fmt.Printf("  ⚠  Wrong choice \"%s\" — valid options are A, B, C, or D only.\n", raw)
		}
	}
}

func getGrade(pct float64) string {
	switch {
	case pct >= 90:
		return "A — Distinction"
	case pct >= 75:
		return "B — Merit"
	case pct >= 60:
		return "C — Credit"
	case pct >= 50:
		return "D — Pass"
	default:
		return "F — Fail"
	}
}

func printBanner() {
	fmt.Println()
	fmt.Println("  ╔══════════════════════════════════════════════════════════╗")
	fmt.Println("  ║        A L G E B R A   Q U I Z  —  20 Questions         ║")
	fmt.Println("  ║                   Test Your Skills!                     ║")
	fmt.Println("  ╚══════════════════════════════════════════════════════════╝")
}

func printProgressBar(current, total int) {
	filled := current * 40 / total
	bar := strings.Repeat("█", filled) + strings.Repeat("░", 40-filled)
	fmt.Printf("\n  Progress [%s] %d/%d\n", bar, current, total)
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func pad(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat(" ", n-len(s))
}

// ─── Question Bank (25 questions; 20 randomly chosen each run) ───────────────

func buildQuestions() []*Question {
	return []*Question{
		{
			Text:         "Solve for x:  2x + 6 = 14",
			Options:      []string{"x = 3", "x = 4", "x = 5", "x = 6"},
			CorrectIndex: 1,
			Explanation:  "Subtract 6 from both sides: 2x = 8, then divide by 2: x = 4.",
		},
		{
			Text:         "Simplify:  3x + 5x",
			Options:      []string{"8x²", "15x", "8x", "2x"},
			CorrectIndex: 2,
			Explanation:  "Combine like terms: 3x + 5x = 8x.",
		},
		{
			Text:         "What is x in:  x / 4 = 7?",
			Options:      []string{"x = 11", "x = 3", "x = 28", "x = 14"},
			CorrectIndex: 2,
			Explanation:  "Multiply both sides by 4: x = 28.",
		},
		{
			Text:         "Expand:  2(3x − 4)",
			Options:      []string{"6x − 4", "6x − 8", "3x − 8", "5x − 6"},
			CorrectIndex: 1,
			Explanation:  "Distribute: 2×3x = 6x and 2×(−4) = −8, giving 6x − 8.",
		},
		{
			Text:         "Solve:  5x − 3 = 2x + 9",
			Options:      []string{"x = 2", "x = 3", "x = 4", "x = 6"},
			CorrectIndex: 2,
			Explanation:  "5x − 2x = 9 + 3 → 3x = 12 → x = 4.",
		},
		{
			Text:         "Factorise:  x² − 9",
			Options:      []string{"(x−3)(x−3)", "(x+9)(x−1)", "(x+3)(x−3)", "(x−9)(x+1)"},
			CorrectIndex: 2,
			Explanation:  "Difference of two squares: x²−9 = (x+3)(x−3).",
		},
		{
			Text:         "If y = 3x − 2 and x = 5, what is y?",
			Options:      []string{"y = 11", "y = 13", "y = 17", "y = 10"},
			CorrectIndex: 1,
			Explanation:  "y = 3(5) − 2 = 15 − 2 = 13.",
		},
		{
			Text:         "Solve the inequality:  2x + 1 > 7",
			Options:      []string{"x > 4", "x > 3", "x < 3", "x > 6"},
			CorrectIndex: 1,
			Explanation:  "Subtract 1: 2x > 6; divide by 2: x > 3.",
		},
		{
			Text:         "What is the slope of the line:  y = 4x + 7?",
			Options:      []string{"7", "4", "11", "−4"},
			CorrectIndex: 1,
			Explanation:  "In y = mx + b, the slope m = 4.",
		},
		{
			Text:         "Solve simultaneously:  x + y = 10  and  x − y = 4",
			Options:      []string{"x=7, y=3", "x=6, y=4", "x=8, y=2", "x=5, y=5"},
			CorrectIndex: 0,
			Explanation:  "Add the equations: 2x = 14 → x = 7; then y = 10 − 7 = 3.",
		},
		{
			Text:         "Simplify:  (x³)(x⁴)",
			Options:      []string{"x¹²", "x⁷", "x^34", "2x⁷"},
			CorrectIndex: 1,
			Explanation:  "Product rule: x^m × x^n = x^(m+n) → x^(3+4) = x⁷.",
		},
		{
			Text:         "What are the roots of:  x² − 5x + 6 = 0?",
			Options:      []string{"x=1 and x=6", "x=2 and x=3", "x=−2 and x=−3", "x=3 and x=6"},
			CorrectIndex: 1,
			Explanation:  "Factorise: (x−2)(x−3) = 0 → x = 2 or x = 3.",
		},
		{
			Text:         "What is the y-intercept of:  3x + 2y = 12?",
			Options:      []string{"y = 4", "y = 6", "y = 3", "y = 2"},
			CorrectIndex: 1,
			Explanation:  "Set x = 0: 2y = 12 → y = 6.",
		},
		{
			Text:         "Simplify:  (2x²y)(3xy³)",
			Options:      []string{"5x³y⁴", "6x³y⁴", "6x²y³", "5x²y⁴"},
			CorrectIndex: 1,
			Explanation:  "Multiply coefficients (2×3=6) and add exponents: x³ and y⁴.",
		},
		{
			Text:         "Solve:  |x − 3| = 7",
			Options:      []string{"x = 10 only", "x = −4 or x = 10", "x = 4 or x = 10", "x = −10 or x = 4"},
			CorrectIndex: 1,
			Explanation:  "x−3 = 7 → x=10, or x−3 = −7 → x = −4.",
		},
		{
			Text:         "Which expression equals  (x + 2)²?",
			Options:      []string{"x² + 4", "x² + 2x + 4", "x² + 4x + 4", "x² + 4x + 2"},
			CorrectIndex: 2,
			Explanation:  "(x+2)² = x² + 2(2)x + 4 = x² + 4x + 4.",
		},
		{
			Text:         "If f(x) = 2x² − 3, what is f(−2)?",
			Options:      []string{"5", "−11", "11", "−5"},
			CorrectIndex: 0,
			Explanation:  "f(−2) = 2(−2)² − 3 = 2(4) − 3 = 8 − 3 = 5.",
		},
		{
			Text:         "Solve for x:  3(x + 4) = 2(x + 9)",
			Options:      []string{"x = 4", "x = 6", "x = 5", "x = 3"},
			CorrectIndex: 1,
			Explanation:  "3x + 12 = 2x + 18 → x = 6.",
		},
		{
			Text:         "What is the discriminant of:  2x² + 3x − 2 = 0?",
			Options:      []string{"7", "16", "25", "1"},
			CorrectIndex: 2,
			Explanation:  "Δ = b²−4ac = 9 − 4(2)(−2) = 9 + 16 = 25.",
		},
		{
			Text:         "Simplify:  (x² − 4) / (x + 2)",
			Options:      []string{"x + 2", "x − 2", "x² − 2", "x"},
			CorrectIndex: 1,
			Explanation:  "x²−4 = (x+2)(x−2); cancel (x+2) to get x − 2.",
		},
		{
			Text:         "Solve:  log₂(x) = 5",
			Options:      []string{"x = 10", "x = 25", "x = 32", "x = 64"},
			CorrectIndex: 2,
			Explanation:  "log₂(x) = 5 means x = 2⁵ = 32.",
		},
		{
			Text:         "What is the sum of the roots of:  x² − 7x + 10 = 0?",
			Options:      []string{"10", "−7", "7", "5"},
			CorrectIndex: 2,
			Explanation:  "By Vieta's formulas, sum of roots = −b/a = 7.",
		},
		{
			Text:         "What is the vertex of  y = (x − 3)² + 2?",
			Options:      []string{"(3, 2)", "(−3, 2)", "(3, −2)", "(2, 3)"},
			CorrectIndex: 0,
			Explanation:  "Vertex form y = (x−h)²+k gives vertex (h, k) = (3, 2).",
		},
		{
			Text:         "Solve:  2^(x+1) = 16",
			Options:      []string{"x = 2", "x = 3", "x = 4", "x = 5"},
			CorrectIndex: 1,
			Explanation:  "16 = 2⁴, so x+1 = 4 → x = 3.",
		},
		{
			Text:         "If 3^x = 81, what is x?",
			Options:      []string{"x = 3", "x = 4", "x = 27", "x = 9"},
			CorrectIndex: 1,
			Explanation:  "3⁴ = 81, so x = 4.",
		},
	}
}
