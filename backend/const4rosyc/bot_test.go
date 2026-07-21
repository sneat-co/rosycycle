package const4rosyc

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProdBotID(t *testing.T) {
	assert.True(t, strings.HasSuffix(ProdBotID, "Bot"))
}
