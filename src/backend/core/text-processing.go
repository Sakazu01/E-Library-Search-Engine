package core

import (
	"regexp"
	"strings"

	"github.com/aaaton/golem/v4"
	"github.com/aaaton/golem/v4/dicts/en"
	"github.com/bbalet/stopwords"
	"github.com/kljensen/snowball"
)

type KMP struct {
	str string
	lps []int // Longest prefix suffix
}

var nonAlphaRegex = regexp.MustCompile(`[^a-z\s]+`)

func PreprocessText(text string) []string {
	// 1. remove stopwords
	textWithoutStopwords := stopwords.CleanString(text, "en", true)

	// 2. convert ke lowercase
	textLower := strings.ToLower(textWithoutStopwords)

	// 3. hapus Punctuation, kayak tanda baca, angka dll
	textClean := nonAlphaRegex.ReplaceAllString(textLower, " ")

	// 4. Tokenisasi
	rawTokens := strings.Fields(textClean)

	var finalTokens []string
	lemmatizer, err := golem.New(en.New())
	if err != nil {
		panic(err)
	}
	for _, token := range rawTokens {
		if len(token) < 3 {
			continue
		}
		lemma := lemmatizer.Lemma(token)
		if !lemmatizer.InDict(lemma) {
			continue
		}
		// 5. Stemming
		stemmed, err := snowball.Stem(lemma, "english", true)
		if err == nil {
			if len(stemmed) >= 3 {
				finalTokens = append(finalTokens, stemmed)
			}
		} else {
			finalTokens = append(finalTokens, lemma)
		}
	}

	return finalTokens
}

func MakeKMP(str string) KMP {
	str = strings.ToLower(str)
	var kmp KMP
	kmp.str = str
	kmp.lps = make([]int, len(str))
	kmp.lps[0] = 0
	j := 0
	for i := 1; i < len(str); i++ {
		for j != 0 && str[j] != str[i] {
			j = kmp.lps[j-1]
		}
		if str[j] == str[i] {
			j++
		}
		kmp.lps[i] = j
	}
	return kmp
}

func MatchSubstring(str string, kmp KMP) int {
	str = strings.ToLower(str)
	i := 0
	j := 0
	for ; i < len(str); i++ {
		for j != 0 && kmp.str[j] != str[i] {
			j = kmp.lps[j-1]
		}
		if kmp.str[j] == str[i] {
			j++
		}
		if j == len(kmp.lps) {
			break
		}
	}
	if j == len(kmp.lps) {
		return i
	} else {
		return -1
	}
}
