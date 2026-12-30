$ErrorActionPreference = 'Stop'
$targets = docker buildx bake --print | ConvertFrom-Json
if ($LASTEXITCODE -ne 0) { throw 'Could not read the Bake targets' }
foreach ($name in $targets.group.default.targets) {
    $image = $targets.target.$name.tags[0]
    $version = ($image.Split(':')[-1]).Split('-')[0]
    Write-Host "Testing $image"
    docker run --rm --pull=never --network=none --hostname=localhost `
        --cap-drop=ALL --security-opt=no-new-privileges `
        --mount "type=bind,src=$PSScriptRoot,dst=/tests,readonly" `
        $image bash /tests/smoke.sh $version
    if ($LASTEXITCODE -ne 0) { throw "Failed: $image" }
}
