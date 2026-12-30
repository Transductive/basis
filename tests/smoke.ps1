$ErrorActionPreference = 'Stop'
$targets = docker buildx bake --print | ConvertFrom-Json
if ($LASTEXITCODE -ne 0) { throw 'Could not read the Bake targets' }
foreach ($name in $targets.group.default.targets) {
    $tags = $targets.target.$name.tags
    $image = $tags[0]
    $ids = docker image inspect --format '{{.Id}}' @tags
    if ($LASTEXITCODE -ne 0 -or @($ids | Select-Object -Unique).Count -ne 1) {
        throw "Missing or mismatched local tags for $name"
    }
    $version = ($image.Split(':')[-1]).Split('-')[0]
    Write-Host "Testing $image"
    docker run --rm --pull=never --network=none --hostname=localhost `
        --cap-drop=ALL --security-opt=no-new-privileges `
        --mount "type=bind,src=$PSScriptRoot,dst=/tests,readonly" `
        $image bash /tests/smoke.sh $version $name
    if ($LASTEXITCODE -ne 0) { throw "Failed: $image" }
}
