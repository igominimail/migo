package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"
	"time"
	"unicode"
)

const maxWrongGuesses = 6

var defaultWords = []string{
	"gopher",
	"variable",
	"function",
	"compiler",
	"package",
	"interface",
}

type game struct {
	word    string
	guessed map[rune]bool
	wrong   int
}

func newGame(words []string) *game {
	if len(words) == 0 {
		words = defaultWords
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	word := words[rng.Intn(len(words))]

	return &game{
		word:    strings.ToLower(word),
		guessed: make(map[rune]bool),
	}
}

func (g *game) guess(input string) (message string, valid bool) {
	input = strings.TrimSpace(strings.ToLower(input))
	if len([]rune(input)) != 1 {
		return "Please enter exactly one letter.", false
	}

	letter := []rune(input)[0]
	if !unicode.IsLetter(letter) {
		return "Please enter a letter from A-Z.", false
	}

	if g.guessed[letter] {
		return fmt.Sprintf("You already guessed %q.", letter), false
	}

	g.guessed[letter] = true
	if strings.ContainsRune(g.word, letter) {
		return fmt.Sprintf("Nice! %q is in the word.", letter), true
	}

	g.wrong++
	return fmt.Sprintf("Nope! %q is not in the word.", letter), true
}

func (g *game) maskedWord() string {
	letters := make([]string, 0, len([]rune(g.word)))
	for _, letter := range g.word {
		if g.guessed[letter] {
			letters = append(letters, string(letter))
		} else {
			letters = append(letters, "_")
		}
	}
	return strings.Join(letters, " ")
}

func (g *game) guessedLetters() string {
	letters := make([]string, 0, len(g.guessed))
	for letter := range g.guessed {
		letters = append(letters, string(letter))
	}
	sort.Strings(letters)
	if len(letters) == 0 {
		return "none"
	}
	return strings.Join(letters, ", ")
}

func (g *game) won() bool {
	for _, letter := range g.word {
		if !g.guessed[letter] {
			return false
		}
	}
	return true
}

func (g *game) lost() bool {
	return g.wrong >= maxWrongGuesses
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	game := newGame(defaultWords)

	fmt.Println("Welcome to Hangman!")
	fmt.Printf("Guess the word one letter at a time. You can miss %d times.\n\n", maxWrongGuesses)

	for !game.won() && !game.lost() {
		fmt.Printf("Word: %s\n", game.maskedWord())
		fmt.Printf("Wrong guesses left: %d\n", maxWrongGuesses-game.wrong)
		fmt.Printf("Guessed letters: %s\n", game.guessedLetters())
		fmt.Print("Enter a letter: ")

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to read input: %v\n", err)
			os.Exit(1)
		}

		message, _ := game.guess(input)
		fmt.Println(message)
		fmt.Println()
	}

	if game.won() {
		fmt.Printf("You won! The word was %q.\n", game.word)
		return
	}

	fmt.Printf("Game over! The word was %q.\n", game.word)
}
