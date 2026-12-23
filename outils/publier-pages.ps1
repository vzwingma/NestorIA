<#
.SYNOPSIS
  Publie les HTML Archify et Graphify sur GitHub Pages (branche gh-pages) et met à jour le wiki.

.DESCRIPTION
  Lancé en local, depuis n'importe où. Les HTML ne sont pas versionnés dans la branche principale
  (voir .gitignore) : ce script les copie dans un clone de travail de la branche gh-pages, puis
  met à jour la page Diagrammes du wiki (dépôt voisin NestorIA.wiki) avec les liens publics.
  Ne touche jamais à main.

.PARAMETER SansPush
  Prépare les commits locaux (gh-pages et wiki) sans rien pousser.

.PARAMETER Wiki
  Chemin du dépôt wiki. Par défaut : ..\NestorIA.wiki à côté du dépôt.
#>
[CmdletBinding()]
param(
    [switch]$SansPush,
    [string]$Wiki
)

$ErrorActionPreference = 'Stop'

$racine = (git -C $PSScriptRoot rev-parse --show-toplevel).Trim()
$origine = (git -C $racine remote get-url origin).Trim() -replace '\.git$', ''
if ($origine -notmatch 'github\.com[:/](?<proprio>[^/]+)/(?<depot>[^/]+)$') { throw "Origine GitHub introuvable : $origine" }
$proprio = $Matches.proprio
$depot = $Matches.depot
$urlPages = "https://$($proprio.ToLower()).github.io/$depot"
if (-not $Wiki) { $Wiki = Join-Path (Split-Path $racine -Parent) "$depot.wiki" }

# Source locale -> chemin publié
$pages = @(
    @{ Source = 'docs\.archify\architecture-globale\architecture-globale.html'; Cible = 'architecture-globale.html'; Titre = 'Architecture globale'; Desc = 'Vue d''ensemble cible : clients, services AWS, hub et équipements de la maison.' },
    @{ Source = 'docs\.archify\architecture-hub\architecture-hub.html'; Cible = 'architecture-hub.html'; Titre = 'Architecture du hub'; Desc = 'Composants du hub Go, adaptateurs Zigbee2MQTT et deCONZ, jetons, configuration.' },
    @{ Source = 'docs\.archify\liaison-tydom\liaison-tydom.html'; Cible = 'liaison-tydom.html'; Titre = 'Liaison Tydom'; Desc = 'Hub et relais de chiffrement : deux processus dans le même conteneur.' },
    @{ Source = 'docs\.archify\erd-modele\erd-modele.html'; Cible = 'erd-modele.html'; Titre = 'Modèle de données'; Desc = 'Pièces, équipements et groupes (configuration YAML), références par UUID.' },
    @{ Source = 'docs\.archify\analyse-code\analysis\repo.analysis.html'; Cible = 'analyse-code.html'; Titre = 'Analyse de code du hub'; Desc = 'Couplage, cycles et complexité du code Go (Archify code-analysis).' },
    @{ Source = 'docs\graphify\graph.html'; Cible = 'graphe-code.html'; Titre = 'Graphe de connaissance du code'; Desc = 'Graphe interactif des fichiers, symboles et relations (Graphify).' }
)

$manquants = $pages | Where-Object { -not (Test-Path (Join-Path $racine $_.Source)) }
if ($manquants) {
    throw "HTML introuvables (régénérez-les avec Archify ou Graphify) :`n  $($manquants.Source -join "`n  ")"
}

# Dépôt de travail dédié, réutilisé d'une exécution à l'autre (sans fichiers de main, sans suppression)
$travail = Join-Path $env:LOCALAPPDATA "$depot-gh-pages"
if (-not (Test-Path (Join-Path $travail '.git'))) {
    git init --quiet -b gh-pages $travail
    git -C $travail remote add origin "$origine.git"
}
git -C $travail fetch --quiet origin
$existe = git -C $travail ls-remote --heads origin gh-pages
if ($existe) {
    git -C $travail reset --quiet --hard origin/gh-pages
    if ($LASTEXITCODE -ne 0) { throw 'Mise à jour de gh-pages impossible.' }
}

foreach ($p in $pages) {
    Copy-Item (Join-Path $racine $p.Source) (Join-Path $travail $p.Cible) -Force
}
Set-Content (Join-Path $travail '.nojekyll') '' -Encoding ascii

$revision = (git -C $racine rev-parse --short HEAD).Trim()
$date = Get-Date -Format 'yyyy-MM-dd'
$liens = ($pages | ForEach-Object { "    <li><a href=""$($_.Cible)"">$($_.Titre)</a> : $($_.Desc)</li>" }) -join "`n"
$index = @"
<!doctype html>
<html lang="fr">
<head><meta charset="utf-8"><title>NestorIA : diagrammes</title>
<style>body{font-family:system-ui,sans-serif;max-width:46rem;margin:3rem auto;padding:0 1rem;line-height:1.5}li{margin:.5rem 0}small{color:#666}</style></head>
<body>
  <h1>NestorIA : diagrammes</h1>
  <ul>
$liens
  </ul>
  <small>Générés depuis le commit $revision, publiés le $date.</small>
</body>
</html>
"@
Set-Content (Join-Path $travail 'index.html') $index -Encoding utf8

git -C $travail add -A
git -C $travail diff --cached --quiet
if ($LASTEXITCODE -eq 0) {
    Write-Host 'GitHub Pages : rien à publier, déjà à jour.'
} else {
    git -C $travail commit --quiet -m "docs: publie les diagrammes ($revision)" -m 'Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>'
    if (-not $SansPush) {
        git -C $travail push --quiet -u origin gh-pages
        if ($LASTEXITCODE -ne 0) { throw 'Push gh-pages refusé.' }
        # Active Pages sur gh-pages si ce n'est pas déjà fait ; échec toléré (droits)
        gh api "repos/$proprio/$depot/pages" --silent 2>$null
        if ($LASTEXITCODE -ne 0) {
            gh api -X POST "repos/$proprio/$depot/pages" -f 'source[branch]=gh-pages' -f 'source[path]=/' --silent 2>$null
            if ($LASTEXITCODE -ne 0) { Write-Warning "Activez Pages à la main : Settings > Pages > Branch gh-pages, dossier /." }
        }
    }
}

# Page du wiki
if (-not (Test-Path (Join-Path $Wiki '.git'))) { throw "Dépôt wiki introuvable : $Wiki" }
$tableau = ($pages | ForEach-Object { "| [$($_.Titre)]($urlPages/$($_.Cible)) | $($_.Desc) |" }) -join "`n"
$md = @"
# Diagrammes

Pages interactives Graphify de [Nestor.IA]($urlPages/).

| Page | Contenu |
|---|---|
$tableau

Générées depuis le commit ``$revision`` (publiées le $date). Les sources lisibles par les agents sont dans ``docs/.archify/`` et ``docs/graphify/`` du dépôt.
"@
Set-Content (Join-Path $Wiki 'Diagrammes.md') $md -Encoding utf8

$accueil = Join-Path $Wiki 'Home.md'
if (-not (Select-String -Path $accueil -Pattern 'Diagrammes' -Quiet)) {
    Add-Content $accueil "`n- [Diagrammes](Diagrammes)" -Encoding utf8
}
git -C $Wiki add Diagrammes.md Home.md
git -C $Wiki diff --cached --quiet
if ($LASTEXITCODE -ne 0) {
    git -C $Wiki commit --quiet -m "docs: page Diagrammes (liens GitHub Pages, $revision)" -m 'Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>'
    if (-not $SansPush) { git -C $Wiki push --quiet origin HEAD }
} else {
    Write-Host 'Wiki : déjà à jour.'
}

Write-Host "Terminé. Pages : $urlPages/ $(if ($SansPush) { '(rien poussé)' })"
