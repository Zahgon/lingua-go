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

package lingua

type trainingDataLanguageModel struct {
	language            Language
	absoluteFrequencies map[ngram]uint32
	relativeFrequencies map[ngram]float64
}

type testDataLanguageModel struct {
	ngrams [][]ngram
}

func newTrainingDataLanguageModel(
	text []string,
	language Language,
	ngramLength int,
	charClass string,
	lowerNgramAbsoluteFrequencies map[ngram]uint32,
) trainingDataLanguageModel {
	_ = "STUB: not implemented"
	return *new(trainingDataLanguageModel)
}

func newTestDataLanguageModel(words []string, ngramLength int) testDataLanguageModel {
	_ = "STUB: not implemented"
	return *new(testDataLanguageModel)
}

func computeAbsoluteFrequencies(
	text []string,
	ngramLength int,
	charClass string,
) map[ngram]uint32 {
	_ = "STUB: not implemented"
	return nil
}

func computeRelativeFrequencies(
	ngramLength int,
	absoluteFrequencies map[ngram]uint32,
	lowerNgramAbsoluteFrequencies map[ngram]uint32,
) map[ngram]float64 {
	_ = "STUB: not implemented"
	return nil
}
