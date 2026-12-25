package actions

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"app/models"
)

// The model's text is checked sentence by sentence and fails closed: a sentence stays only if every word is an
// ordinary linking word or comes from the facts it is about. That keeps out invented findings, judgements, causes,
// advice and measured values without having to list them all.

var (
	sentenceEnd = regexp.MustCompile(`([.!?])\s+`)
	wordPattern = regexp.MustCompile(`[a-z]+(?:-[a-z0-9]+)*[0-9]*|[0-9]+(?:\.[0-9]+)?`)
	nightNumber = regexp.MustCompile(`\bnight ([0-9]+)\b`)
	plainText   = strings.NewReplacer("₂", "2", "₃", "3", "’", "'", "‑", "-", "–", "-", "patient's", "patient", ",", " ", "%", " ")
)

func wordSet(text string) map[string]bool {
	out := map[string]bool{}
	for _, w := range wordPattern.FindAllString(normalise(text), -1) {
		out[w] = true
	}

	return out
}

func normalise(text string) string {
	return strings.Join(strings.Fields(plainText.Replace(strings.ToLower(text))), " ")
}

var patientWords = wordSet(`a an the is are was were be has have had of in on at by for to from with and which that this it its
	patient year-old years year old aged result results show shows showed indicate indicates indicated put puts place places placed
	classify classifies classified group severity obstructive sleep apnea osa study during minute minutes min required needed
	he she his her their they falls fall`)

var comparisonWords = wordSet(`a an the is are was were has have had of in on at by for with and both also group groups patients patient
	median medians value values than compared to among all measure measures`)

var directions = map[string]int{"higher": 1, "highest": 1, "lower": -1, "lowest": -1}

// CheckOverview returns the sentences the facts support and how many were removed.
func CheckOverview(facts *models.SummaryFacts, text string) (string, int) {
	supported := comparisonSentence
	if !isComparison(facts) {
		supported = patientSentence
	}
	kept, removed := []string{}, 0
	for _, s := range strings.Split(sentenceEnd.ReplaceAllString(strings.TrimSpace(text), "$1\n"), "\n") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if !slices.Contains(kept, s) && supported(facts, normalise(s)) {
			kept = append(kept, s)
		} else {
			removed++
		}
	}

	return strings.Join(kept, " "), removed
}

// patientSentence allows the words of the flags the sentence names, for the one night it names.
func patientSentence(facts *models.SummaryFacts, sentence string) bool {
	night := 0
	mentions := nightNumber.FindAllStringSubmatch(sentence, -1)
	allowed := wordSet(facts.Person)
	switch {
	case len(mentions) == 1:
		night = slices.IndexFunc(facts.Columns, func(c models.SummaryColumn) bool {
			return normalise(c.Label) == mentions[0][0]
		})
		if night < 0 {
			return false
		}
		allowed["night"], allowed[mentions[0][1]] = true, true
	case len(mentions) > 1:
		return false
	}

	about := false
	for w := range wordSet(facts.Person) {
		about = about || (w != "age" && w != "years" && hasPhrase(sentence, w))
	}
	for _, flag := range facts.Columns[night].Flags {
		if !slices.ContainsFunc(flag.Topics, func(topic string) bool { return hasPhrase(sentence, topic) }) {
			continue
		}
		if len(mentions) == 0 && len(facts.Columns) > 1 {
			return false
		}
		about = true
		for w := range wordSet(flag.Text) {
			allowed[w] = true
		}
	}

	return about && onlyWords(sentence, patientWords, allowed)
}

// comparisonSentence reads "group, direction, measures" and checks every direction against the medians. A second
// group is allowed only at the end, as the one compared with.
func comparisonSentence(facts *models.SummaryFacts, sentence string) bool {
	type label struct {
		text    string
		group   bool
		ordinal int
	}
	var labels []label
	for i, c := range facts.Columns {
		labels = append(labels, label{normalise(c.Label), true, i})
	}
	for i, m := range facts.Measures {
		labels = append(labels, label{normalise(m.Label), false, i})
	}
	// Longest first, so "non-sleepy osa" is not read as "sleepy osa".
	slices.SortStableFunc(labels, func(a, b label) int { return cmp.Compare(len(b.text), len(a.text)) })

	type claim struct{ measure, direction int }
	var claims []claim
	subject, other, direction := -1, -1, 0
	words := strings.Fields(strings.Map(func(r rune) rune {
		if strings.ContainsRune(".;:()!?", r) {
			return ' '
		}
		return r
	}, sentence))
	for at := 0; at < len(words); {
		rest := strings.Join(words[at:], " ")
		i := slices.IndexFunc(labels, func(l label) bool { return rest == l.text || strings.HasPrefix(rest, l.text+" ") })
		switch {
		case i >= 0 && labels[i].group:
			if subject < 0 {
				subject = labels[i].ordinal
			} else if other < 0 && labels[i].ordinal != subject {
				other = labels[i].ordinal
			} else {
				return false
			}
			at += len(strings.Fields(labels[i].text))
		case i >= 0:
			if subject < 0 || other >= 0 || direction == 0 {
				return false
			}
			claims = append(claims, claim{labels[i].ordinal, direction})
			at += len(strings.Fields(labels[i].text))
		case directions[words[at]] != 0:
			direction = directions[words[at]]
			at++
		case comparisonWords[words[at]]:
			at++
		default:
			return false
		}
	}

	for _, c := range claims {
		medians := facts.Measures[c.measure].Medians
		for g, median := range medians {
			if g == subject || (other >= 0 && g != other) {
				continue
			}
			if cmp.Compare(medians[subject], median) != c.direction {
				return false
			}
		}
	}

	return len(claims) > 0
}

func hasPhrase(sentence, phrase string) bool {
	words := " " + strings.Join(wordPattern.FindAllString(sentence, -1), " ") + " "

	return strings.Contains(words, " "+phrase+" ")
}

func onlyWords(sentence string, sets ...map[string]bool) bool {
	for _, w := range wordPattern.FindAllString(sentence, -1) {
		if !slices.ContainsFunc(sets, func(set map[string]bool) bool { return set[w] }) {
			return false
		}
	}

	return true
}
