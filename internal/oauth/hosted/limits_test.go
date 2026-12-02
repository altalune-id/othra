package hosted

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/altalune-id/othra/internal/kernel/ratelimit"
)

func TestFormIPRuleAllowsSixtyAMinute(t *testing.T) {
	assert.Equal(t, ratelimit.Rule{Name: "hosted-form-ip", Rate: 60, Per: time.Minute, Burst: 60}, FormIPRule())
}

func TestPageIPRuleAllowsSixHundredAMinute(t *testing.T) {
	assert.Equal(t, ratelimit.Rule{Name: "hosted-page-ip", Rate: 600, Per: time.Minute, Burst: 300}, PageIPRule())
}
