package ask

import (
	"os/exec"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/stretchr/testify/require"

	"github.com/muratoffalex/gachigazer/internal/logger"
	"github.com/muratoffalex/gachigazer/internal/markdown"
	"github.com/muratoffalex/gachigazer/internal/service"
	"github.com/muratoffalex/gachigazer/internal/telegram"
)

func TestMessageBuilderTrimsLongResponse(t *testing.T) {
	cat, err := exec.LookPath("cat")
	require.NoError(t, err)
	localizer, err := service.NewLocalizer("en")
	require.NoError(t, err)
	log := logger.NewTestLogger()
	tg := telegram.NewBotClient(nil, log, *markdown.NewMarkdownProcessor(cat, log))
	builder := NewMessageBuilder(tg, localizer).WithContext(false).WithMetadata(false)

	for _, text := range []string{
		strings.Repeat("a", 5000),
		strings.Repeat("я", 5000),
		strings.Repeat("😀", 3000),
	} {
		response := NewResponse()
		response.SetContent(text)
		message := builder.SetResponse(response).Build()

		require.LessOrEqual(t, len(utf16.Encode([]rune(message))), telegramMaxLength)
		require.True(t, utf8.ValidString(message))
		require.Contains(t, message, "Max length reached")
		require.True(t, strings.HasSuffix(message, BotMessageMarker))
	}
}
