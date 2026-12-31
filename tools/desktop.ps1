#requires -Version 7.0
$ErrorActionPreference = 'Stop'
$a = ConvertFrom-Json -InputObject $env:RINB_ARGS -NoEnumerate
if ($env:RIN_MCP -eq '1') {throw 'Interactive desktop required'}
function Get-Text($en, $cn, $tw, $hk) {
    switch ($env:RINB_UI) {
        'zh-CN' { $cn }
        'zh-TW' { $tw }
        'zh-HK' { $hk }
        default { $en }
    }
}
function Show-SafeText([string]$Text) {
    $Text -replace '[\p{Cf}\x00-\x08\x0b\x0c\x0e-\x1f\x7f-\x9f]', '?'
}
switch ($a[0]) {
    'open' {
        if ($a.Count -gt 2) { throw 'open [path or URL]' }
        $target = if ($a.Count -eq 1) { '.' } else { $a[1] }
        if ($target -notmatch '^https?://') {
            $item = Get-Item -LiteralPath $target
            if (!$item.PSIsContainer -and $item.Extension -notin '.txt','.md','.png','.jpg','.jpeg','.pdf','.webp','.gif','.csv','.log') {
                throw 'Use a folder, a supported document or an HTTP(S) URL.'
            }
            $target = $item.FullName
        }
        $start = [Diagnostics.ProcessStartInfo]::new($target)
        $start.UseShellExecute = $true
        [void][Diagnostics.Process]::Start($start)
    }
    'notify' {
        if ($a.Count -ne 2 -or !$a[1]) {throw 'notify "message"'}
        Add-Type -AssemblyName System.Windows.Forms
        $icon = [Windows.Forms.NotifyIcon]::new()
        try {
            $icon.Icon = [Drawing.SystemIcons]::Information
            $icon.Visible = $true
            $icon.ShowBalloonTip(3000,'Rinb',$a[1],[Windows.Forms.ToolTipIcon]::Info)
            Start-Sleep -Seconds 3
        } finally { $icon.Dispose() }
    }
    'clip' {
        if ($a.Count -gt 2) {throw 'clip [show | copy | history]'}
        $action = if ($a.Count -eq 1) {'show'} else {$a[1]}
        switch ($action) {
            'show' { Show-SafeText (Get-Clipboard -Raw) }
            'copy' {
                if (![Console]::IsInputRedirected) {throw 'printf "text" | clip copy'}
                $value = [Console]::In.ReadToEnd()
                if (!$value -or $value.Length -gt 1048576) { throw 'Expected 1 to 1048576 characters' }
                Set-Clipboard -Value $value
            }
            'history' {
                if ([Console]::IsInputRedirected -or [Console]::IsOutputRedirected) {throw 'Interactive console required'}
                $items = [Collections.Generic.List[string]]::new()
                while ($true) {
                    Write-Host (Get-Text 'Rinb clipboard · session only, list discarded on exit' 'Rinb 剪贴板 · 仅本次会话，退出即丢弃列表' 'Rinb 剪貼簿 · 僅本次會話，退出即丟棄列表' 'Rinb 剪貼板 · 僅本次會話，退出即丟棄列表')
                    for ($i=0; $i -lt $items.Count; $i++) {
                        $preview = $items[$i].Substring(0,[math]::Min(42,$items[$i].Length))
                        Write-Host ("{0,2}  {1}" -f ($i+1),(Show-SafeText ($preview -replace '\s+',' ')))
                    }
                    $key = Read-Host (Get-Text '[S] Save current text  [number] Copy  [D number] Remove  [C] Clear list  [Q] Quit' '[S] 收藏当前文本  [编号] 复制  [D 编号] 移除  [C] 清空列表  [Q] 退出' '[S] 收藏當前文本  [編號] 複製  [D 編號] 移除  [C] 清空列表  [Q] 退出' '[S] 收藏當前文本  [編號] 複製  [D 編號] 移除  [C] 清空列表  [Q] 退出')
                    if (!$key -or $key -eq 'q') {break}
                    if ($key -eq 's') {
                        $value = Get-Clipboard -Raw
                        if (!$value -or $value.Length -gt 65536) {Write-Warning (Get-Text 'Text must contain 1 to 65536 characters' '仅支持 1 到 65536 字符的文本' '僅支援 1 到 65536 字元的文本' '僅支持 1 到 65536 字符的文本');continue}
                        [void]$items.Remove($value)
                        $items.Insert(0,$value)
                        if ($items.Count -gt 20) {$items.RemoveAt(20)}
                    } elseif ($key -eq 'c') {$items.Clear()}
                    elseif ($key -match '^(d )?([1-9][0-9]?)$') {
                        $index = [int]$Matches[2]-1
                        if ($index -ge $items.Count) {continue}
                        if ($Matches[1]) {$items.RemoveAt($index)}
                        else {Set-Clipboard -Value $items[$index]}
                    }
                }
            }
            default {throw 'clip [show | copy | history]'}
        }
    }
    default {throw 'open | clip | notify'}
}
