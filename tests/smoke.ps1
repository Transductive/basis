param([switch]$Cluster)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$plan = docker buildx bake --print | ConvertFrom-Json
$tags = $plan.target.'flink-jvm'.tags
if ($tags.Count -ne 2) { throw 'Expected both flink-jvm tags' }
$ids = docker image inspect --format '{{.Id}}' @tags
if (@($ids | Select-Object -Unique).Count -ne 1) { throw 'Image aliases differ' }

$image = $tags[0]
$version = $image.Split(':')[-1].Split('-')[0]
$common = @('--pull=never', '--cap-drop=ALL', '--security-opt=no-new-privileges')
Write-Host "Testing $image"
if (!$Cluster) {
    docker run --rm @common --network=none --hostname=localhost `
        --mount "type=bind,src=$PSScriptRoot,dst=/tests,readonly" `
        $image bash /tests/smoke.sh $version
    return
}

# Keep both roles on a private network and publish no host ports.
$network = docker network create --internal "basis-$([guid]::NewGuid())"
$common += @('--network', $network, '--env', 'JOB_MANAGER_RPC_ADDRESS=jm',
             '--env', 'FLINK_PROPERTIES=rest.address: jm')
$jm = $tm = $null
try {
    $jm = docker run -d @common --network-alias jm $image jobmanager
    $tm = docker run -d @common $image taskmanager
    $deadline = (Get-Date).AddSeconds(60)
    while (!(docker logs $tm 2>&1 | Select-String 'Successful registration at resource manager')) {
        if ((Get-Date) -gt $deadline) { throw 'TaskManager registration timed out' }
        Start-Sleep -Seconds 1
    }
    docker exec $jm timeout 90 flink run -m jm:8081 -p 1 examples/streaming/WordCount.jar
} catch {
    if ($jm) { docker logs --tail 30 $jm }
    if ($tm) { docker logs --tail 30 $tm }
    throw
} finally {
    if ($tm) { docker container rm --force $tm | Out-Null }
    if ($jm) { docker container rm --force $jm | Out-Null }
    docker network rm $network | Out-Null
}
