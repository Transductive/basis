$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$plan = docker buildx bake --print | ConvertFrom-Json -AsHashtable
if (!$plan.target.Count) { throw 'No Flink releases selected' }

# Refresh once, then hold both databases constant across the comparison.
$common = @('--no-progress', '--disable-telemetry', '--skip-version-check', '--timeout', '15m')
trivy image @common --download-db-only
trivy image @common --download-java-db-only
$scanner = trivy version --format json | ConvertFrom-Json -DateKind String
$levels = 'UNKNOWN', 'LOW', 'MEDIUM', 'HIGH', 'CRITICAL'

function Measure-Image {
    param($Name, $Reference, $Image)
    $file = "$out/$Name.json"
    trivy image @common --image-src docker --platform $platform --scanners vuln `
        --pkg-types os,library --list-all-pkgs --ignore-unfixed=false --ignorefile '' `
        --skip-db-update --skip-java-db-update --offline-scan `
        --format json --output $file $Reference
    $report = Get-Content -Raw $file | ConvertFrom-Json -AsHashtable
    $os = @($report.Results | Where-Object Class -eq 'os-pkgs')
    $java = @($report.Results | Where-Object Type -eq 'jar')
    if (!$os.Packages -or !$java.Packages) {
        throw "Missing OS or Java inventory for $Reference"
    }
    if ($report.Metadata.ImageID -ne $Image.Id) {
        throw "The image changed while scanning $Reference"
    }

    # A CVE can affect several packages. Assign its highest reported severity once.
    $findings = @($report.Results.Vulnerabilities | Where-Object VulnerabilityID)
    $cves = @($findings | Where-Object VulnerabilityID -match '^CVE-')
    $unique = @($cves | Sort-Object { $levels.IndexOf($_.Severity) } -Descending |
        Group-Object VulnerabilityID | ForEach-Object { $_.Group[0] })
    $metrics = [ordered]@{
        'Docker size (MB)' = [math]::Round($Image.Size / 1e6, 1)
        'Distinct CVEs' = $unique.Count
    }
    foreach ($level in 'Critical','High','Medium','Low','Unknown') {
        $metrics[$level] = @($unique | Where-Object Severity -eq $level).Count
    }
    $metrics['With a published fix'] = @($cves | Where-Object FixedVersion |
        Sort-Object VulnerabilityID -Unique).Count
    $metrics['OS CVEs'] = @($os.Vulnerabilities | Where-Object VulnerabilityID -Match '^CVE-' |
        Sort-Object VulnerabilityID -Unique).Count
    $metrics['Java CVEs'] = @($java.Vulnerabilities | Where-Object VulnerabilityID -Match '^CVE-' |
        Sort-Object VulnerabilityID -Unique).Count
    $metrics['CVE findings'] = $cves.Count
    $metrics['Other advisory IDs'] = @($findings | Where-Object VulnerabilityID -NotMatch '^CVE-' |
        Sort-Object VulnerabilityID -Unique).Count
    $metrics['OS packages'] = $os.Packages.Count
    $metrics['Java packages'] = $java.Packages.Count
    return $metrics
}

$rows = foreach ($target in $plan.target.Values) {
    $version = $target.args.FLINK_VERSION
    $upstream = $target.args.FLINK_IMAGE
    $wolfi = $target.tags[0]
    $local = (docker image inspect $wolfi | ConvertFrom-Json)[0]
    $platform = "$($local.Os)/$($local.Architecture)"
    Write-Host "Comparing Flink $version on $platform"
    try {
        $base = (docker image inspect $upstream 2>$null | ConvertFrom-Json)[0]
    } catch [System.Management.Automation.NativeCommandExitException] {
        # A separate builder may have the source only in its own cache.
        docker pull --quiet --platform $platform $upstream | Out-Null
        $base = (docker image inspect $upstream | ConvertFrom-Json)[0]
    }
    if ("$($base.Os)/$($base.Architecture)" -ne $platform) {
        throw "Flink $version images must be for the same platform ($platform)"
    }
    $out = "dist/scan/$version"
    New-Item -ItemType Directory -Force $out | Out-Null
    $before = Measure-Image upstream $upstream $base
    $after = Measure-Image wolfi $wolfi $local
    $summary = @(
        "# Flink $version image comparison ($platform)"
        ''
        "- Apache Flink  $upstream"
        "- Basis Wolfi  $wolfi ($($local.Id))"
        ''
        "Scanned $([DateTime]::UtcNow.ToString('u')) with Trivy $($scanner.Version)."
        "Vulnerability DB $($scanner.VulnerabilityDB.UpdatedAt) | Java DB $($scanner.JavaDB.UpdatedAt)"
        ''
        '| Metric               | Apache Flink | Basis Wolfi |      Change |'
        '|:---------------------|-------------:|------------:|------------:|'
        foreach ($key in $before.Keys) {
            $diff = $after[$key] - $before[$key]
            '| {0,-20} | {1,12} | {2,11} | {3,11:+0.#;-0.#;0} |' -f $key, $before[$key], $after[$key], $diff
        }
        ''
        'Docker size uses local image bytes in decimal MB. Change is Wolfi minus Apache.'
        'Each CVE counts once at its highest severity. Findings include repeated package matches.'
        'Counts reflect detected packages and vendor advisories. Bundled dependencies can be missed.'
    )
    $summary | Set-Content "$out/comparison.md"
    [pscustomobject]@{
        Version = $version
        Platform = $platform
        ApacheMB = $before['Docker size (MB)']
        WolfiMB = $after['Docker size (MB)']
        ApacheCVEs = $before['Distinct CVEs']
        WolfiCVEs = $after['Distinct CVEs']
        ApacheOS = $before['OS CVEs']
        WolfiOS = $after['OS CVEs']
        ApacheJava = $before['Java CVEs']
        WolfiJava = $after['Java CVEs']
        ApacheId = $base.Id
        WolfiId = $local.Id
    }
}

$rows | Export-Csv dist/scan/comparison.csv
$summary = @(
    '# Flink image comparisons'
    ''
    "Trivy $($scanner.Version) | Vulnerability DB $($scanner.VulnerabilityDB.UpdatedAt) | Java DB $($scanner.JavaDB.UpdatedAt)"
    ''
    '| Flink | Apache MB | Wolfi MB | Apache CVEs | Wolfi CVEs | Apache OS | Wolfi OS | Apache Java | Wolfi Java |'
    '|:------|----------:|---------:|------------:|-----------:|----------:|---------:|------------:|-----------:|'
    foreach ($r in $rows) {
        "| [$($r.Version)]($($r.Version)/comparison.md) | $($r.ApacheMB) | $($r.WolfiMB) | $($r.ApacheCVEs) | $($r.WolfiCVEs) | $($r.ApacheOS) | $($r.WolfiOS) | $($r.ApacheJava) | $($r.WolfiJava) |"
    }
    ''
    'Sizes are local Docker bytes in decimal MB. Each row compares the same Flink release.'
    'Each CVE counts once per image. OS and Java counts can overlap. A zero means no detected matches.'
)
$summary | Set-Content dist/scan/comparison.md
$summary
