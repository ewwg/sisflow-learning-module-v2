$ErrorActionPreference = 'Stop'

$notificationsDir = Join-Path (Get-Location) 'notifications'
$emailPath = Join-Path $notificationsDir 'email.go'
$telegramPath = Join-Path $notificationsDir 'telegram.go'

foreach ($path in @($emailPath, $telegramPath)) {
    if (-not (Test-Path -LiteralPath $path)) {
        throw "File not found: $path. Run this script from the repository root."
    }
}

$email = [System.IO.File]::ReadAllText($emailPath)
$emailBefore = $email

# The provider-hardening patch already adds html. Use it to escape HTML body content.
$escapedBody = 'html.EscapeString(msg.Title), html.EscapeString(msg.Body)'
if ($email.Contains($escapedBody)) {
    # Already repaired.
} else {
    $patterns = @(
        '(?m)^([ \t]*)`,[ \t]*sanitizeHeaderValue\(msg\.Title\),[ \t]*msg\.Body\)[ \t]*$',
        '(?m)^([ \t]*)`,[ \t]*msg\.Title,[ \t]*msg\.Body\)[ \t]*$'
    )
    $matchesFound = 0
    foreach ($pattern in $patterns) {
        $count = [regex]::Matches($email, $pattern).Count
        if ($count -gt 0) {
            $matchesFound += $count
            $email = [regex]::Replace($email, $pattern, ('$1`, ' + $escapedBody), 1)
        }
    }
    if ($matchesFound -ne 1) {
        throw "Could not identify exactly one EmailSender HTML body format (matches: $matchesFound). No files have been written."
    }
}

$telegram = [System.IO.File]::ReadAllText($telegramPath)
$telegramBefore = $telegram

$oldCall = '_, err := t.bot.RequestWithContext(ctx, tgMsg)'
$newCall = @'
bot := *t.bot
	client := bot.Client
	if client == nil {
		client = http.DefaultClient
	}
	bot.Client = telegramContextHTTPClient{ctx: ctx, client: client}
	_, err := bot.Send(tgMsg)
'@.TrimEnd()

if ($telegram.Contains($oldCall)) {
    $telegram = $telegram.Replace($oldCall, $newCall)
} elseif (-not $telegram.Contains('telegramContextHTTPClient{ctx: ctx, client: client}')) {
    throw 'Could not find the unsupported RequestWithContext call in telegram.go. No files have been written.'
}

# Add net/http only if it is not already imported.
if ($telegram -notmatch '(?m)^\s*"net/http"\s*$') {
    if ($telegram -match '(?m)^import \(\r?\n') {
        $telegram = [regex]::Replace($telegram, '(?m)^import \(\r?\n', "import (`r`n`t`"net/http`"`r`n", 1)
    } else {
        throw 'Could not find the Go import block in telegram.go. No files have been written.'
    }
}

# Bind the context to the HTTP request made internally by BotAPI.Send, without
# accessing Telegram BotAPI private endpoint fields or mutating the shared bot.
if ($telegram -notmatch 'type telegramContextHTTPClient struct') {
    $wrapper = @'
type telegramContextHTTPClient struct {
	ctx    context.Context
	client interface {
		Do(*http.Request) (*http.Response, error)
	}
}

func (c telegramContextHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return c.client.Do(req.WithContext(c.ctx))
}

'@
    $telegram = [regex]::Replace($telegram, '(?m)^type TelegramSender struct \{', ($wrapper + 'type TelegramSender struct {'), 1)
    if ($telegram -eq $telegramBefore -and -not $telegram.Contains('type telegramContextHTTPClient struct')) {
        throw 'Could not insert the context HTTP client wrapper. No files have been written.'
    }
}

# Validate expected repaired call before writing either file.
if (-not $telegram.Contains('_, err := bot.Send(tgMsg)')) {
    throw 'Telegram repair validation failed. No files have been written.'
}
if (-not $email.Contains($escapedBody)) {
    throw 'Email repair validation failed. No files have been written.'
}

# Write both only after all transformations and validations have succeeded.
[System.IO.File]::WriteAllText($emailPath, $email, [System.Text.UTF8Encoding]::new($false))
[System.IO.File]::WriteAllText($telegramPath, $telegram, [System.Text.UTF8Encoding]::new($false))

Write-Host 'Provider repair applied to notifications/email.go and notifications/telegram.go.' -ForegroundColor Green
Write-Host 'Next: gofmt -w notifications; go test ./notifications -count=1; go test ./... -count=1'
