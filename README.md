# Algebra Quiz
A terminal-based algebra quiz with 20 multiple-choice questions, instant feedback, full answer review, and grade calculation.

## Features
25-question bank; 20 questions selected randomly each run (so re-runs feel fresh)
Topics covered: linear equations, inequalities, factorisation, quadratics,  
simultaneous equations, logarithms, absolute value, indices, functions, and more
Letter grades: A (Distinction), B (Merit), C (Credit), D (Pass), F (Fail)
Full answer review after the quiz: shows your answer, correct answer, and explanation

## Requirements
- Go 1.21 or later  
  Install from https://go.dev/dl/

## Running the quiz
bash
# Clone / download the project, then:
cd algebra-quiz
go run main.go

# Or build a binary first:
go build -o algebra-quiz .
./algebra-quiz          # Linux / macOS
algebra-quiz.exe        # Windows

## Project structure
algebra-quiz/
├── go.mod      # Module file (no external dependencies)
├── main.go     # All source code
└── README.md

## Grading scale
| Score  | Grade |
|--------|-------|
| 90–100% | A — Distinction |
| 75–89%  | B — Merit       |
| 60–74%  | C — Credit      |
| 50–59%  | D — Pass        |
| 0–49%   | F — Fail        |
