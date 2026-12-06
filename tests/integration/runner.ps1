param(
    [string]$Image = 'homelab-zimweb-integration:dev',
    [string]$IndexedArchive = '',
    [switch]$LongRun
)
$ErrorActionPreference = 'Stop'
docker build --target integration-test -t $Image .
if ($LASTEXITCODE -ne 0) { throw 'Integration image build failed' }
$arguments = @('run', '--rm', '--network', 'none', '--cap-drop', 'ALL')
if ($IndexedArchive) {
    $path = (Resolve-Path -LiteralPath $IndexedArchive).Path
    $arguments += @('--mount', "type=bind,source=$path,target=/data/archive.zim,readonly",
        '-e', 'ZIMWEB_TEST_INDEXED_ARCHIVE=/data/archive.zim')
}
if ($env:ZIMWEB_TEST_RUN) { $arguments += @('-e', "ZIMWEB_TEST_RUN=$env:ZIMWEB_TEST_RUN") }
if ($LongRun) { $arguments += @('-e', 'ZIMWEB_TEST_LONG_RUN=1') }
$arguments += $Image
docker @arguments
if ($LASTEXITCODE -ne 0) { throw 'Integration tests failed' }
