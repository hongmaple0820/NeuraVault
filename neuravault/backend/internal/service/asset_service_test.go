package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSliceToJSONB(t *testing.T) {
	tags := []string{"AI", "art", "design"}
	result := sliceToJSONB(tags)

	assert.Equal(t, "AI", result["0"])
	assert.Equal(t, "art", result["1"])
	assert.Equal(t, "design", result["2"])
}

func TestSliceToJSONB_XSS(t *testing.T) {
	tags := []string{"<script>alert(1)</script>", "normal"}
	result := sliceToJSONB(tags)

	assert.Equal(t, "&lt;script&gt;alert(1)&lt;/script&gt;", result["0"])
	assert.Equal(t, "normal", result["1"])
}

func TestSanitizeTags(t *testing.T) {
	tags := []string{"AI", "art", "design"}
	result := sanitizeTags(tags)

	assert.Equal(t, "AI", result["0"])
	assert.Equal(t, "art", result["1"])
	assert.Equal(t, "design", result["2"])
}

func TestSanitizeTags_XSS(t *testing.T) {
	tags := []string{"<script>alert(1)</script>", "normal"}
	result := sanitizeTags(tags)

	assert.Equal(t, "&lt;script&gt;alert(1)&lt;/script&gt;", result["0"])
	assert.Equal(t, "normal", result["1"])
}

func TestGetCreatorSharePercent(t *testing.T) {
	assert.Equal(t, 0.50, getCreatorSharePercent(1))
	assert.Equal(t, 0.60, getCreatorSharePercent(2))
	assert.Equal(t, 0.70, getCreatorSharePercent(3))
	assert.Equal(t, 0.80, getCreatorSharePercent(4))
	assert.Equal(t, 0.50, getCreatorSharePercent(0))
	assert.Equal(t, 0.50, getCreatorSharePercent(5))
}