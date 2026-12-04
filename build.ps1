# Copyright (c) 2026 HalKlein.
# SPDX-License-Identifier: MIT
<#
.SYNOPSIS
构建带图标、版本信息和 DPI 清单的 Windows 便携程序。
.DESCRIPTION
下载锁定依赖，默认执行测试与静态检查，再生成原生资源和优化后的可执行文件。
启用 Package 时附带使用说明、许可证和第三方声明，并输出 ZIP 与 SHA-256 校验文件。
.PARAMETER Version
发布版本号，写入应用版本信息与 ZIP 文件名。
.PARAMETER Architecture
目标架构：amd64 或 arm64。资源生成工具始终在宿主架构上执行。
.PARAMETER Go
Go 命令名或完整路径；项目要求 Go 1.27.3 或更新版本。
.PARAMETER OutputDirectory
可执行文件和随附文档的输出目录；相对路径以工程根目录为基准。
留空使用 dist/Leafhush-windows-<架构>，可另选目录以避开正在运行的旧程序。
.PARAMETER Package
额外生成发布 ZIP 及其 SHA-256 文件，位置固定在工程的 dist 目录。
.PARAMETER SkipTests
跳过测试和 go vet；适用于此前已完成验证的构建或第二种架构的交叉编译。
.EXAMPLE
.\build.ps1 -Package
.EXAMPLE
.\build.ps1 -Architecture arm64 -Package -SkipTests
.NOTES
作者：HalKlein
执行前保存目标架构与 CGO 环境变量，结束后恢复，避免影响后续终端构建。
#>
[CmdletBinding()]
param(
    [string]$Version = '0.1.2',
    [ValidateSet('amd64','arm64')][string]$Architecture = 'amd64',
    [string]$Go = 'go',
    [string]$OutputDirectory = '',
    [switch]$Package,
    [switch]$SkipTests
)
$ErrorActionPreference = 'Stop'
if ($Version -notmatch '^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$') { throw 'Use a semantic version such as 0.1.2.' }
Push-Location $PSScriptRoot
$oldArch = $env:GOARCH
$oldOS = $env:GOOS
$oldCGO = $env:CGO_ENABLED
try {
    $goVersion = & $Go version
    if ($LASTEXITCODE -ne 0 -or $goVersion -notmatch 'go1\.(\d+)') { throw 'Go 1.27.3 or newer is required.' }
    if ([int]$Matches[1] -lt 27) { throw 'Go 1.27.3 or newer is required.' }
    $env:CGO_ENABLED = '0'
    & $Go mod download
    if ($LASTEXITCODE -ne 0) { throw 'Dependency download failed.' }
    if (-not $SkipTests) {
        & $Go test ./...
        if ($LASTEXITCODE -ne 0) { throw 'Tests failed.' }
        & $Go vet ./...
        if ($LASTEXITCODE -ne 0) { throw 'go vet failed.' }
    }
    # 资源生成工具须在宿主架构运行，随后再切换到要编译的目标架构。
    $env:GOOS='windows'
    $env:GOARCH=& $Go env GOHOSTARCH
    $fileVersion=($Version -split '-')[0]+'.0'
    & $Go tool go-winres make --in winres/winres.json --out cmd/leafhush/rsrc --arch $Architecture --file-version $fileVersion --product-version $Version
    if ($LASTEXITCODE -ne 0) { throw 'Windows resources failed.' }
    $env:GOARCH=$Architecture
    $gitCommit = 'dev'
    if (Test-Path -LiteralPath '.git/refs/heads/main') {
        $gitCommit = & git rev-parse --short HEAD
        if ($LASTEXITCODE -ne 0) { $gitCommit='dev' }
    } elseif ($env:GITHUB_SHA) { $gitCommit=$env:GITHUB_SHA.Substring(0,7) }
    $destination=Join-Path $PSScriptRoot ('dist/Leafhush-windows-'+$Architecture)
    if ($OutputDirectory) { $destination=[IO.Path]::GetFullPath($OutputDirectory) }
    New-Item -ItemType Directory -Path $destination -Force | Out-Null
    $linkerFlags='-s -w -H=windowsgui -X github.com/HalKlein/Leafhush/internal/update.Version='+$Version+' -X github.com/HalKlein/Leafhush/internal/update.Commit='+$gitCommit
    # 去掉调试符号和本机源码路径，使用 GUI 子系统启动，不弹出控制台窗口。
    & $Go build -trimpath -buildvcs=false -ldflags $linkerFlags -o (Join-Path $destination 'Leafhush.exe') ./cmd/leafhush
    if ($LASTEXITCODE -ne 0) { throw 'Build failed.' }
    foreach ($name in @('LICENSE','THIRD_PARTY_NOTICES.md')) { Copy-Item -LiteralPath (Join-Path $PSScriptRoot $name) -Destination (Join-Path $destination $name) }
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'docs/USER_GUIDE.zh-CN.md') -Destination (Join-Path $destination '使用说明.md')
    if ($Package) {
        # 校验值对应最终 ZIP，方便发布后核对下载完整性。
        $archive=Join-Path $PSScriptRoot ('dist/Leafhush-'+$Version+'-windows-'+$Architecture+'.zip')
        Compress-Archive -Path (Join-Path $destination '*') -DestinationPath $archive -Force
        $hash=(Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
        $hashLine=$hash+'  '+[IO.Path]::GetFileName($archive)
        [IO.File]::WriteAllText(($archive+'.sha256'),$hashLine+[Environment]::NewLine,[Text.UTF8Encoding]::new($false))
        Write-Output $archive
    }
    Get-Item -LiteralPath (Join-Path $destination 'Leafhush.exe') | Select-Object FullName,Length
} finally {
    $env:GOARCH=$oldArch
    $env:GOOS=$oldOS
    $env:CGO_ENABLED=$oldCGO
    Pop-Location
}
