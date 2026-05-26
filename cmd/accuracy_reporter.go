/*
 * Copyright © 2021-present Peter M. Stahl pemistahl@gmail.com
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either expressed or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package main

import (
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/abadojack/whatlanggo"
	"github.com/jmhodges/gocld3/cld3"
	"github.com/pemistahl/lingua-go"
)

var zero = big.NewRat(0, 1)

type detectorStatistics struct {
	singleWordStatistic statistic
	wordPairStatistic   statistic
	sentenceStatistic   statistic
	averageAccuracies   map[lingua.Language]*big.Rat
}

type statistic struct {
	languageCounts     map[lingua.Language]int
	languageAccuracies map[lingua.Language]*big.Rat
	entityCount        int
	entityLengthCount  int
}

func newDetectorStatistics() detectorStatistics {
	_ = "STUB: not implemented"
	return *new(detectorStatistics)
}

func newStatistic() statistic { _ = "STUB: not implemented"; return *new(statistic) }

func (ds *detectorStatistics) addSingleWordCounts(language lingua.Language, singleWord string) {
	_ = "STUB: not implemented"
	return
}

func (ds *detectorStatistics) addWordPairCounts(language lingua.Language, wordPair string) {
	_ = "STUB: not implemented"
	return
}

func (ds *detectorStatistics) addSentenceCounts(language lingua.Language, sentence string) {
	_ = "STUB: not implemented"
	return
}

func (ds *detectorStatistics) computeAccuracyValues() { _ = "STUB: not implemented"; return }

func (ds *detectorStatistics) createReportData(language lingua.Language) string {
	_ = "STUB: not implemented"
	return ""
}

func (ds *detectorStatistics) createAggregatedReportRow(language lingua.Language) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *statistic) addLanguageCount(language lingua.Language) { _ = "STUB: not implemented"; return }

func (s *statistic) addEntityCount() { _ = "STUB: not implemented"; return }

func (s *statistic) addEntityLengthCount(entity string) { _ = "STUB: not implemented"; return }

func (s *statistic) mapCountsToAccuracyValues() { _ = "STUB: not implemented"; return }

func (s *statistic) createReportData(
	language lingua.Language,
	description string,
) (*big.Rat, string) {
	_ = "STUB: not implemented"
	return nil, ""
}

func (s *statistic) formatLanguageAccuracies(language lingua.Language) string {
	_ = "STUB: not implemented"
	return ""
}

func main() {
	start := time.Now()

	linguaDetectorWithHighAccuracy := lingua.NewLanguageDetectorBuilder().
		FromAllLanguages().
		WithPreloadedLanguageModels().
		Build()

	linguaDetectorWithLowAccuracy := lingua.NewLanguageDetectorBuilder().
		FromAllLanguages().
		WithLowAccuracyMode().
		WithPreloadedLanguageModels().
		Build()

	cld3Detector, _ := cld3.NewLanguageIdentifier(0, 512)
	defer cld3.FreeLanguageIdentifier(cld3Detector)

	testDataDirectory, _ := filepath.Abs("language-testdata")
	accuracyReportsDirectory, _ := filepath.Abs("accuracy-reports")
	linguaHighAccuracyReportsDirectory := filepath.Join(accuracyReportsDirectory, "lingua-high-accuracy")
	linguaLowAccuracyReportsDirectory := filepath.Join(accuracyReportsDirectory, "lingua-low-accuracy")
	cld3ReportsDirectory := filepath.Join(accuracyReportsDirectory, "cld3")
	whatlangReportsDirectory := filepath.Join(accuracyReportsDirectory, "whatlang")

	err := os.MkdirAll(linguaHighAccuracyReportsDirectory, os.ModePerm)
	if err != nil {
		panic("Lingua reports directory could not be created")
	}

	err = os.MkdirAll(linguaLowAccuracyReportsDirectory, os.ModePerm)
	if err != nil {
		panic("Lingua reports directory could not be created")
	}

	err = os.MkdirAll(cld3ReportsDirectory, os.ModePerm)
	if err != nil {
		panic("CLD3 reports directory could not be created")
	}

	err = os.MkdirAll(whatlangReportsDirectory, os.ModePerm)
	if err != nil {
		panic("Whatlang reports directory could not be created")
	}

	aggregatedReportFilePath := filepath.Join(accuracyReportsDirectory, "aggregated-accuracy-values.csv")
	aggregatedReportFile, err := os.Create(aggregatedReportFilePath)
	if err != nil {
		panic("CSV file could not be created")
	}
	defer aggregatedReportFile.Close()

	aggregatedReportColumns := []string{
		"language",
		"average-whatlang",
		"single-words-whatlang",
		"word-pairs-whatlang",
		"sentences-whatlang",
		"average-cld3",
		"single-words-cld3",
		"word-pairs-cld3",
		"sentences-cld3",
		"average-lingua-low",
		"single-words-lingua-low",
		"word-pairs-lingua-low",
		"sentences-lingua-low",
		"average-lingua-high",
		"single-words-lingua-high",
		"word-pairs-lingua-high",
		"sentences-lingua-high\n",
	}

	_, err = aggregatedReportFile.WriteString(strings.Join(aggregatedReportColumns, ","))
	if err != nil {
		panic("CSV header row could not be written")
	}

	languages := lingua.AllLanguages()
	totalLanguageCount := len(languages)

	for idx, language := range languages {
		fmt.Printf("Writing reports for %v... (%d/%d)\n", language, idx+1, totalLanguageCount)

		singleWords := getFileContent(testDataDirectory, "single-words", language)
		wordPairs := getFileContent(testDataDirectory, "word-pairs", language)
		sentences := getFileContent(testDataDirectory, "sentences", language)

		linguaHighAccuracyStatistics := newDetectorStatistics()
		linguaLowAccuracyStatistics := newDetectorStatistics()
		cld3Statistics := newDetectorStatistics()
		whatlangStatistics := newDetectorStatistics()

		for _, singleWord := range singleWords {
			linguaLanguageInHighAccuracyMode, _ := linguaDetectorWithHighAccuracy.DetectLanguageOf(singleWord)
			linguaHighAccuracyStatistics.addSingleWordCounts(linguaLanguageInHighAccuracyMode, singleWord)

			linguaLanguageInLowAccuracyMode, _ := linguaDetectorWithLowAccuracy.DetectLanguageOf(singleWord)
			linguaLowAccuracyStatistics.addSingleWordCounts(linguaLanguageInLowAccuracyMode, singleWord)

			cld3Language := mapCld3ToLingua(cld3Detector.FindLanguage(singleWord).Language)
			cld3Statistics.addSingleWordCounts(cld3Language, singleWord)

			whatlangLanguage := mapWhatlangToLingua(whatlanggo.DetectLang(singleWord))
			whatlangStatistics.addSingleWordCounts(whatlangLanguage, singleWord)
		}

		for _, wordPair := range wordPairs {
			linguaLanguageInHighAccuracyMode, _ := linguaDetectorWithHighAccuracy.DetectLanguageOf(wordPair)
			linguaHighAccuracyStatistics.addWordPairCounts(linguaLanguageInHighAccuracyMode, wordPair)

			linguaLanguageInLowAccuracyMode, _ := linguaDetectorWithLowAccuracy.DetectLanguageOf(wordPair)
			linguaLowAccuracyStatistics.addWordPairCounts(linguaLanguageInLowAccuracyMode, wordPair)

			cld3Language := mapCld3ToLingua(cld3Detector.FindLanguage(wordPair).Language)
			cld3Statistics.addWordPairCounts(cld3Language, wordPair)

			whatlangLanguage := mapWhatlangToLingua(whatlanggo.DetectLang(wordPair))
			whatlangStatistics.addWordPairCounts(whatlangLanguage, wordPair)
		}

		for _, sentence := range sentences {
			linguaLanguageInHighAccuracyMode, _ := linguaDetectorWithHighAccuracy.DetectLanguageOf(sentence)
			linguaHighAccuracyStatistics.addSentenceCounts(linguaLanguageInHighAccuracyMode, sentence)

			linguaLanguageInLowAccuracyMode, _ := linguaDetectorWithLowAccuracy.DetectLanguageOf(sentence)
			linguaLowAccuracyStatistics.addSentenceCounts(linguaLanguageInLowAccuracyMode, sentence)

			cld3Language := mapCld3ToLingua(cld3Detector.FindLanguage(sentence).Language)
			cld3Statistics.addSentenceCounts(cld3Language, sentence)

			whatlangLanguage := mapWhatlangToLingua(whatlanggo.DetectLang(sentence))
			whatlangStatistics.addSentenceCounts(whatlangLanguage, sentence)
		}

		linguaHighAccuracyStatistics.computeAccuracyValues()
		linguaLowAccuracyStatistics.computeAccuracyValues()
		cld3Statistics.computeAccuracyValues()
		whatlangStatistics.computeAccuracyValues()

		linguaHighAccuracyReport := linguaHighAccuracyStatistics.createReportData(language)
		linguaLowAccuracyReport := linguaLowAccuracyStatistics.createReportData(language)
		cld3Report := cld3Statistics.createReportData(language)
		whatlangReport := whatlangStatistics.createReportData(language)

		linguaHighAccuracyAggregatedReportRow := linguaHighAccuracyStatistics.createAggregatedReportRow(language)
		linguaLowAccuracyAggregatedReportRow := linguaLowAccuracyStatistics.createAggregatedReportRow(language)
		cld3AggregatedReportRow := cld3Statistics.createAggregatedReportRow(language)
		whatlangAggregatedReportRow := whatlangStatistics.createAggregatedReportRow(language)
		totalAggregatedReportRow := fmt.Sprintf(
			"%s,%s,%s,%s,%s\n",
			language,
			whatlangAggregatedReportRow,
			cld3AggregatedReportRow,
			linguaLowAccuracyAggregatedReportRow,
			linguaHighAccuracyAggregatedReportRow,
		)

		_, err = aggregatedReportFile.WriteString(totalAggregatedReportRow)
		if err != nil {
			panic("CSV data row could not be written")
		}

		reportFileName := fmt.Sprintf("%s.txt", language)
		linguaHighAccuracyReportsFilePath := filepath.Join(linguaHighAccuracyReportsDirectory, reportFileName)
		linguaLowAccuracyReportsFilePath := filepath.Join(linguaLowAccuracyReportsDirectory, reportFileName)
		cld3ReportsFilePath := filepath.Join(cld3ReportsDirectory, reportFileName)
		whatlangReportsFilePath := filepath.Join(whatlangReportsDirectory, reportFileName)

		if len(linguaHighAccuracyReport) > 0 {
			linguaReportsFile, err := os.Create(linguaHighAccuracyReportsFilePath)
			if err != nil {
				panic("Lingua reports file could not be created")
			}

			_, err = linguaReportsFile.WriteString(linguaHighAccuracyReport)
			if err != nil {
				panic("Lingua reports file could not be written")
			}
			linguaReportsFile.Close()
		}

		if len(linguaLowAccuracyReport) > 0 {
			linguaReportsFile, err := os.Create(linguaLowAccuracyReportsFilePath)
			if err != nil {
				panic("Lingua reports file could not be created")
			}

			_, err = linguaReportsFile.WriteString(linguaLowAccuracyReport)
			if err != nil {
				panic("Lingua reports file could not be written")
			}
			linguaReportsFile.Close()
		}

		if len(cld3Report) > 0 {
			cld3ReportsFile, err := os.Create(cld3ReportsFilePath)
			if err != nil {
				panic("CLD3 reports file could not be created")
			}

			_, err = cld3ReportsFile.WriteString(cld3Report)
			if err != nil {
				panic("CLD3 reports file could not be written")
			}
			cld3ReportsFile.Close()
		}

		if len(whatlangReport) > 0 {
			whatlangReportsFile, err := os.Create(whatlangReportsFilePath)
			if err != nil {
				panic("Whatlang reports file could not be created")
			}

			_, err = whatlangReportsFile.WriteString(whatlangReport)
			if err != nil {
				panic("Whatlang reports file could not be written")
			}
			whatlangReportsFile.Close()
		}

		fmt.Println("Done\n")
	}

	elapsed := time.Since(start)
	fmt.Printf("All accuracy reports successfully written in %.0f seconds\n", elapsed.Seconds())
}

func getFileContent(testDataDirectory, subdirectory string, language lingua.Language) []string {
	_ = "STUB: not implemented"
	return nil
}

func mapCld3ToLingua(isoCode string) lingua.Language {
	_ = "STUB: not implemented"
	return *new(lingua.Language)
}

func mapWhatlangToLingua(language whatlanggo.Lang) lingua.Language {
	_ = "STUB: not implemented"
	return *new(lingua.Language)
}
