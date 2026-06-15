package localtts

import (
	"context"
	"fmt"
	"io/ioutil"
	"krillin-ai/internal/storage"
	"krillin-ai/log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"go.uber.org/zap"
)

type EdgeTtsClient struct {
}

func NewEdgeTtsClient() *EdgeTtsClient {
	return &EdgeTtsClient{}
}

func (c *EdgeTtsClient) Text2Speech(text, voice, outputFile string) error {
	// æ¸…ç†è¯­éŸ³åç§°ä¸­çš„é¢å¤–ç©ºæ ¼
	voice = strings.TrimSpace(voice)

	// ç¡®ä¿è¾“å‡ºç›®å½•å­˜åœ¨
	outputDir := filepath.Dir(outputFile)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.GetLogger().Error("åˆ›å»ºè¾“å‡ºç›®å½•å¤±è´¥", zap.String("dir", outputDir), zap.Error(err))
		return fmt.Errorf("åˆ›å»ºè¾“å‡ºç›®å½•å¤±è´¥: %w", err)
	}

	// èŽ·å–ç»å¯¹è·¯å¾„
	absOutputFile, err := filepath.Abs(outputFile)
	if err != nil {
		log.GetLogger().Error("èŽ·å–è¾“å‡ºæ–‡ä»¶ç»å¯¹è·¯å¾„å¤±è´¥", zap.Error(err))
		return fmt.Errorf("èŽ·å–è¾“å‡ºæ–‡ä»¶ç»å¯¹è·¯å¾„å¤±è´¥: %w", err)
	}
	absOutputDir := filepath.Dir(absOutputFile)

	// åˆ›å»ºä¸´æ—¶æ–‡ä»¶æ¥å­˜å‚¨æ–‡æœ¬å†…å®¹ï¼Œé¿å…å‘½ä»¤è¡Œå‚æ•°è½¬ä¹‰é—®é¢˜
	tempFile, err := ioutil.TempFile(absOutputDir, "edge_tts_text_*.txt")
	if err != nil {
		log.GetLogger().Error("åˆ›å»ºä¸´æ—¶æ–‡ä»¶å¤±è´¥", zap.Error(err))
		return fmt.Errorf("åˆ›å»ºä¸´æ—¶æ–‡ä»¶å¤±è´¥: %w", err)
	}
	tempFileName := tempFile.Name()

	// ç¡®ä¿åœ¨å‡½æ•°ç»“æŸæ—¶æ¸…ç†ä¸´æ—¶æ–‡ä»¶
	defer func() {
		tempFile.Close()
		if err := os.Remove(tempFileName); err != nil {
			log.GetLogger().Warn("æ¸…ç†ä¸´æ—¶æ–‡ä»¶å¤±è´¥", zap.String("file", tempFileName), zap.Error(err))
		}
	}()

	// å°†æ–‡æœ¬å†™å…¥ä¸´æ—¶æ–‡ä»¶
	if _, err := tempFile.WriteString(text); err != nil {
		log.GetLogger().Error("å†™å…¥ä¸´æ—¶æ–‡ä»¶å¤±è´¥", zap.Error(err))
		return fmt.Errorf("å†™å…¥ä¸´æ—¶æ–‡ä»¶å¤±è´¥: %w", err)
	}
	tempFile.Close() // ç¡®ä¿æ–‡ä»¶è¢«å†™å…¥

	// é‡è¯•æœºåˆ¶
	if shouldUseWindowsOfflineTTS(voice) {
		log.GetLogger().Info("using Windows offline TTS voice", zap.String("voice", voice), zap.String("output_file", absOutputFile))
		if err := c.windowsSpeechFallback(tempFileName, voice, absOutputFile); err == nil {
			return nil
		} else {
			log.GetLogger().Warn("Windows offline TTS direct attempt failed, falling back to edge-tts", zap.Error(err))
		}
	}

	maxRetries := 3
	for attempt := 1; attempt <= maxRetries; attempt++ {
		log.GetLogger().Info("edge-ttsè½¬å½•å°è¯•",
			zap.Int("attempt", attempt),
			zap.Int("maxRetries", maxRetries),
			zap.String("text_length", fmt.Sprintf("%d", len(text))))

		err := c.attemptTTS(tempFileName, voice, absOutputFile, attempt)
		if err == nil {
			// æˆåŠŸç”Ÿæˆ
			log.GetLogger().Info("edge-ttsè½¬å½•å®Œæˆ", zap.String("output file", absOutputFile))
			if _, err := os.Stat(absOutputFile); os.IsNotExist(err) {
				log.GetLogger().Error("edge-tts è¾“å‡ºæ–‡ä»¶ä¸å­˜åœ¨", zap.String("output file", absOutputFile))
				return fmt.Errorf("edge-tts è¾“å‡ºæ–‡ä»¶ä¸å­˜åœ¨: %s", absOutputFile)
			}
			return nil
		}

		log.GetLogger().Warn("edge-ttsè½¬å½•å¤±è´¥ï¼Œå‡†å¤‡é‡è¯•",
			zap.Int("attempt", attempt),
			zap.Error(err))

		// å¦‚æžœä¸æ˜¯æœ€åŽä¸€æ¬¡å°è¯•ï¼Œç­‰å¾…ä¸€æ®µæ—¶é—´å†é‡è¯•
		if attempt < maxRetries {
			waitTime := time.Duration(attempt) * 2 * time.Second
			log.GetLogger().Info("ç­‰å¾…é‡è¯•", zap.Duration("waitTime", waitTime))
			time.Sleep(waitTime)
		}
	}

	if runtime.GOOS == "windows" {
		log.GetLogger().Warn("edge-tts failed after retries, trying Windows offline TTS fallback",
			zap.String("voice", voice),
			zap.String("output_file", absOutputFile))
		if err := c.windowsSpeechFallback(tempFileName, voice, absOutputFile); err == nil {
			log.GetLogger().Info("Windows offline TTS fallback completed", zap.String("output file", absOutputFile))
			return nil
		} else {
			log.GetLogger().Error("Windows offline TTS fallback failed", zap.Error(err))
		}
	}

	return fmt.Errorf("edge-ttsè½¬å½•å¤±è´¥ï¼Œå·²é‡è¯•%dæ¬¡", maxRetries)
}

func shouldUseWindowsOfflineTTS(voice string) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	normalizedVoice := strings.ToLower(strings.TrimSpace(voice))
	return strings.HasPrefix(normalizedVoice, "microsoft ") || strings.HasPrefix(normalizedVoice, "pt-br-")
}

func (c *EdgeTtsClient) attemptTTS(tempFileName, voice, absOutputFile string, attempt int) error {
	// ä½¿ç”¨æ–°çš„edge-ttså‘½ä»¤å‚æ•°ï¼ˆæ–‡ä»¶è¾“å…¥æ–¹å¼ï¼‰
	cmdArgs := []string{
		"--text-file", tempFileName,
		"--voice", voice,
		"--output", absOutputFile,
		"--format", "wav",
		"--sample_rate", "44100",
	}

	// åˆ›å»ºå¸¦è¶…æ—¶çš„ä¸Šä¸‹æ–‡
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second) // 60ç§’è¶…æ—¶
	defer cancel()

	cmd := exec.CommandContext(ctx, storage.EdgeTtsPath, cmdArgs...)
	log.GetLogger().Info("edge-ttsè½¬å½•å¼€å§‹",
		zap.String("cmd", cmd.String()),
		zap.String("temp_file", tempFileName),
		zap.String("output_file", absOutputFile),
		zap.Int("attempt", attempt))

	output, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.GetLogger().Error("edge-tts cmd è¶…æ—¶", zap.String("output", string(output)), zap.Error(err))
			return fmt.Errorf("edge-tts æ‰§è¡Œè¶…æ—¶")
		}
		log.GetLogger().Error("edge-tts cmd æ‰§è¡Œå¤±è´¥", zap.String("output", string(output)), zap.Error(err))
		return err
	}

	return nil
}

func (c *EdgeTtsClient) windowsSpeechFallback(tempFileName, voice, absOutputFile string) error {
	script := `
param($TextFile, $OutputFile, $RequestedVoice)
Add-Type -AssemblyName System.Speech
$text = Get-Content -LiteralPath $TextFile -Raw -Encoding UTF8
$synth = New-Object System.Speech.Synthesis.SpeechSynthesizer
try {
  $ptVoice = $synth.GetInstalledVoices() |
    Where-Object { $_.VoiceInfo.Culture.Name -eq 'pt-BR' } |
    Select-Object -First 1
  if ($ptVoice -ne $null) {
    $synth.SelectVoice($ptVoice.VoiceInfo.Name)
  } elseif ($RequestedVoice) {
    try { $synth.SelectVoice($RequestedVoice) } catch {}
  }
  $synth.SetOutputToWaveFile($OutputFile)
  $synth.Speak($text)
} finally {
  $synth.Dispose()
}
`
	scriptFile, err := os.CreateTemp(filepath.Dir(absOutputFile), "windows_tts_*.ps1")
	if err != nil {
		return fmt.Errorf("create Windows offline TTS script: %w", err)
	}
	scriptFileName := scriptFile.Name()
	if _, err := scriptFile.WriteString(script); err != nil {
		scriptFile.Close()
		os.Remove(scriptFileName)
		return fmt.Errorf("write Windows offline TTS script: %w", err)
	}
	if err := scriptFile.Close(); err != nil {
		os.Remove(scriptFileName)
		return fmt.Errorf("close Windows offline TTS script: %w", err)
	}
	defer os.Remove(scriptFileName)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		ctx,
		"powershell",
		"-NoProfile",
		"-ExecutionPolicy",
		"Bypass",
		"-File",
		scriptFileName,
		tempFileName,
		absOutputFile,
		voice,
	)

	output, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("Windows offline TTS fallback timed out")
	}
	if err != nil {
		return fmt.Errorf("Windows offline TTS fallback command failed: %w, output: %s", err, string(output))
	}
	if _, err := os.Stat(absOutputFile); err != nil {
		return fmt.Errorf("Windows offline TTS fallback output missing: %w", err)
	}
	return nil
}
