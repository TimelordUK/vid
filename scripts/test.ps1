# Runs everything CI runs, locally: gofmt check, go vet, go test in both modules (the
# nvim oracle is its own module, DESIGN §8.2), a short fuzz pass.
#   ./scripts/test.ps1                # all; the oracle skips without nvim
#   ./scripts/test.ps1 -Fuzz 0        # skip fuzzing
#   ./scripts/test.ps1 -Fuzz 2000     # fuzz longer: thousands of inputs per target
#   ./scripts/test.ps1 -RequireNvim   # fail, not skip, without nvim (CI)
param(
    # thousands of inputs per fuzz target; 0 to skip. A count, not a time: a timed
    # -fuzztime sometimes ends in "context deadline exceeded" with no failure (Q-012)
    [int]$Fuzz = 100,
    [switch]$RequireNvim
)
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
Push-Location $root
try {
    $files = gofmt -l .
    if ($files) { $files; throw 'gofmt needed' }
    foreach ($mod in '.', 'oracle') {
        Push-Location $mod
        try {
            go vet ./...
            if ($LASTEXITCODE) { throw "go vet failed in $mod" }
            if ($mod -eq 'oracle' -and $RequireNvim) { $env:VID_REQUIRE_NVIM = '1' }
            # The oracle reads ../testdata/cases, outside its module, where Go's test
            # cache does not look: an edited case file would pass as "(cached)".
            if ($mod -eq 'oracle') { go test -count=1 ./... } else { go test ./... }
            if ($LASTEXITCODE) { throw "go test failed in $mod" }
        } finally {
            Remove-Item Env:VID_REQUIRE_NVIM -ErrorAction Ignore
            Pop-Location
        }
    }

    if ($Fuzz -gt 0) {
        # @('./pkg', 'FuzzName', weight) per target, as they land (Q-003, V-001, C-001).
        # The weight scales -Fuzz for targets whose inputs cost more: FuzzGraphemes
        # checks every offset against uniseg, about 50 times slower than the rest.
        $targets = @(
            @('./text', 'FuzzApply', 1),
            @('./text', 'FuzzGraphemes', 0.02),
            @('./key', 'FuzzParse', 1),
            @('./motion', 'FuzzMotions', 1)
        )
        foreach ($t in $targets) {
            $n = [Math]::Max(1000, [int]($Fuzz * 1000 * $t[2]))
            go test $t[0] -run '^$' -fuzz "^$($t[1])$" -fuzztime "$($n)x"
            if ($LASTEXITCODE) { throw "fuzz $($t[1]) failed" }
        }
    }
} finally {
    Pop-Location
}
