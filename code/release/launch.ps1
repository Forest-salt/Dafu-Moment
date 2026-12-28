param([ValidateSet('start','stop','status','prepare')][string]$Action='start',[int]$Port=8095)
$ErrorActionPreference='Stop'
Set-Location -LiteralPath $PSScriptRoot
function Invoke-DafuDocker {
    & docker @args
    if ($LASTEXITCODE -ne 0) { throw "Docker operation failed ($LASTEXITCODE)" }
}
if (!(Test-Path -LiteralPath 'runtime.env')) {
    if ($Action -notin 'start','prepare') {throw 'Start first.'}
    $existing=Invoke-DafuDocker volume ls -q --filter label=com.docker.compose.project=dafu-release
    if ($existing) {throw 'Existing volumes found. Restore the original runtime.env before restarting.'}
    $rng=[Security.Cryptography.RandomNumberGenerator]::Create()
    $lines=foreach($name in 'DB_PASSWORD','JWT_SECRET','AI_ENC_KEY','MINIO_PASSWORD','FZU_CAS_INITIAL_PASSWORD'){
        $bytes=New-Object byte[] 32
        $rng.GetBytes($bytes)
        $name+'='+[BitConverter]::ToString($bytes).Replace('-','')
    }
    $rng.Dispose()
    $lines | Set-Content runtime.env -Encoding ascii
}
$env:DAFU_PORT=$Port
$dc=@('compose','--env-file','runtime.env','-p','dafu-release','-f','compose.yaml')
if ($Action -eq 'stop'){Invoke-DafuDocker @dc stop;return}
if ($Action -eq 'status'){Invoke-DafuDocker @dc ps;return}
foreach($line in Get-Content SHA256SUMS){
    $hash,$file=$line -split '  ',2
    if((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $hash){throw "Checksum mismatch $file"}
}
Invoke-DafuDocker load -i services.tar
if($Action -eq 'start'){Invoke-DafuDocker load -i app.tar}
Invoke-DafuDocker @dc up --no-build -d --wait --wait-timeout 420 mysql redis minio matting
if(!(Test-Path .seeded)){
    Invoke-DafuDocker @dc run --rm --no-deps seed | Out-Null
    Invoke-DafuDocker @dc run --rm --no-deps seed node enrich.cjs --apply
    Set-Content .seeded 'Ready' -Encoding ascii
}
if($Action -eq 'prepare'){return}
Invoke-DafuDocker @dc up --no-build -d --wait --wait-timeout 180
Invoke-DafuDocker @dc ps
$url="http://127.0.0.1:$Port"
if((Invoke-RestMethod "$url/api/health").code -ne 0){throw 'API not ready'}
Write-Host "DAFU MOMENT $url"
