package main

import "testing"

func TestGuessTracksCorrectAndWrongLetters(t *testing.T) {
	g := &game{word: "gopher", guessed: map[rune]bool{}}

	msg, valid := g.guess("g")
	if !valid {
		t.Fatalf("expected valid guess, got invalid with message %q", msg)
	}
	if g.wrong != 0 {
		t.Fatalf("expected no wrong guesses, got %d", g.wrong)
	}

	msg, valid = g.guess("z")
	if !valid {
		t.Fatalf("expected valid wrong guess, got invalid with message %q", msg)
	}
	if g.wrong != 1 {
		t.Fatalf("expected one wrong guess, got %d", g.wrong)
	}
}

func TestGuessRejectsInvalidInput(t *testing.T) {
	g := &game{word: "gopher", guessed: map[rune]bool{}}

	if _, valid := g.guess("ab"); valid {
		t.Fatal("expected multi-letter input to be invalid")
	}

	if _, valid := g.guess("1"); valid {
		t.Fatal("expected non-letter input to be invalid")
	}

	g.guessed['g'] = true
	if _, valid := g.guess("g"); valid {
		t.Fatal("expected repeated guess to be invalid")
	}
}

func TestMaskedWordAndWinState(t *testing.T) {
	g := &game{word: "go", guessed: map[rune]bool{'g': true}}

	if got, want := g.maskedWord(), "g _"; got != want {
		t.Fatalf("maskedWord() = %q, want %q", got, want)
	}
	if g.won() {
		t.Fatal("game should not be won yet")
	}

	g.guessed['o'] = true
	if !g.won() {
		t.Fatal("game should be won after all letters are guessed")
	}
}

func TestLostState(t *testing.T) {
	g := &game{word: "go", guessed: map[rune]bool{}, wrong: maxWrongGuesses}
	if !g.lost() {
		t.Fatal("game should be lost at max wrong guesses")
	}
}
