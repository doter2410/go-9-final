package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	t.Run("negative and Zero size", func(t *testing.T) {
		assert.Empty(t, generateRandomElements(-15), "zero size should return empty slice")
		assert.Empty(t, generateRandomElements(-16), "negative size should return empty slice")
	})
	t.Run("positive size", func(t *testing.T) {
		size := 10
		resultSize := generateRandomElements(size)
		assert.Len(t, resultSize, size, "slice length should match the requested size")
	})
}

func TestMaximum(t *testing.T) {
	t.Run("empty slice and len zero slice", func(t *testing.T) {
		var data []int
		assert.Equal(t, 0, maximum(data), "nil slice should return 0")
		data = []int{}
		assert.Equal(t, 0, maximum(data), "zero slice should return 0")
	})

	t.Run("check true maximum number", func(t *testing.T) {
		bigNumber := 9999
		data := []int{5, 566, 498, 516, 2315, 9841, 5456, bigNumber, 9135, 89, -145615515}
		assert.Equal(t, bigNumber, maximum(data), "should return max value")
	})
}

func TestMaxChunks(t *testing.T) {
	t.Run("empty slice and len zero slice", func(t *testing.T) {
		var data []int
		assert.Equal(t, 0, maxChunks(data), "nil slice should return 0")
		data = []int{}
		assert.Equal(t, 0, maxChunks(data), "zero slice should return 0")
	})

	t.Run("small length of slice", func(t *testing.T) {
		bigNumber := 5546
		data := []int{25, 656, bigNumber, 4215}
		assert.Equal(t, bigNumber, maxChunks(data), "should return max value from slice which not equal chunks")
	})

	t.Run("compare with linear maximum", func(t *testing.T) {
		checkList := generateRandomElements(1000)
		expected := maximum(checkList)
		actual := maxChunks(checkList)

		assert.Equal(t, expected, actual, "parallel search result must match linear search")
	})

}
