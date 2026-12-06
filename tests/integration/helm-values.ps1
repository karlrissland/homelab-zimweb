param([string]$Helm = 'helm')
$ErrorActionPreference = 'Stop'
$chart = Join-Path $PSScriptRoot '..\..\charts\zimweb'
$scratch = Join-Path ([System.IO.Path]::GetTempPath()) ('zimweb-helm-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $scratch | Out-Null
function New-Values {
    @{
        nfs = @{ server = 'fixture.test'; exportPath = '/exports' }
        archive = @{ relativePath = 'books/archive.zim' }
        image = @{ repository = 'example/zimweb'; tag = 'test' }
    }
}
function Render($values, [bool]$valid = $true) {
    $file = Join-Path $scratch ([guid]::NewGuid().ToString('N') + '.json')
    $values | ConvertTo-Json -Depth 10 | Set-Content -LiteralPath $file -Encoding utf8
    $output = (& $Helm template fixture $chart -f $file 2>&1 | Out-String)
    if ($valid -and $LASTEXITCODE -ne 0) { throw "Valid chart values rejected: $output" }
    if (-not $valid -and $LASTEXITCODE -eq 0) { throw 'Invalid chart values accepted' }
    if ($valid) {
        & $Helm lint $chart -f $file --strict | Out-Null
        if ($LASTEXITCODE -ne 0) { throw 'Chart lint failed' }
    }
    return $output
}
try {
    $render = Render (New-Values)
    if ($render -match 'kind: Ingress') { throw 'Disabled ingress rendered' }
    $service = ($render -split '(?m)^---' | Where-Object { $_ -match 'kind: Service\s' }) -join ''
    if ($service -notmatch 'port: 8080' -or $service -match '8081') { throw 'Management Service isolation failed' }
    if ($render -notmatch 'readOnly: true' -or $render -notmatch 'readOnlyRootFilesystem: true' -or $render -notmatch '/archives/books/archive.zim') { throw 'Read-only archive/runtime settings missing' }
    & $Helm template fixture $chart 2>&1 | Out-Null
    if ($LASTEXITCODE -eq 0) { throw 'Required default configuration was silently invented' }
    foreach ($change in @(
        { param($v) $v.nfs.server = '' },
        { param($v) $v.nfs.exportPath = 'relative' },
        { param($v) $v.image.repository = '' },
        { param($v) $v.image.tag = '' },
        { param($v) $v.archive.relativePath = '/absolute.zim' },
        { param($v) $v.archive.relativePath = '..\outside.zim' },
        { param($v) $v.archive.relativePath = 'books/../outside.zim' },
        { param($v) $v.archive.relativePath = 'C:\outside.zim' },
        { param($v) $v.ingress = @{ enabled = $true } }
    )) {
        $values = New-Values
        & $change $values
        Render $values $false | Out-Null
    }
    $values = New-Values
    $values.archive.relativePath = "books/space $([char]0x03b1).zim"
    $render = Render $values
    if (-not $render.Contains("/archives/$($values.archive.relativePath)")) { throw 'Space/Unicode archive path changed' }
    $values.ingress = @{ enabled = $true; host = 'books.household.test'; className = 'existing'; tls = @{ secretName = 'existing-tls' } }
    $render = Render $values
    foreach ($required in @('kind: Ingress', 'pathType: Prefix', 'ingressClassName: "existing"', 'secretName: "existing-tls"', 'books.household.test')) {
        if (-not $render.Contains($required)) { throw "Ingress setting missing: $required" }
    }
    if ($render -match 'rewrite|auth-url|auth-signin|kind: IngressClass') { throw 'Unexpected auth/rewrite/controller installation' }
    $values.ingress.tls.secretName = ''
    if ((Render $values) -match 'secretName:') { throw 'Empty TLS setting did not select HTTP' }
    Write-Output 'Helm schema, rendering and isolation checks passed.'
}
finally {
    Remove-Item -LiteralPath $scratch -Recurse -Force
}
