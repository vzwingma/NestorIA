import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { test } from 'node:test';
import {
  conditions, dateEcrite, duree, famille, FORMES, heure, journee, lire, lireElement, nomProfil, place, pourcent, resume, valeur, variation,
  type Contenus,
} from '../src/domaine/configuration.ts';

const dossier = new URL('../../../config/', import.meta.url);
const fichiers = readdirSync(dossier)
  .filter((nom) => nom.endsWith('.yaml'))
  .map((nom) => ({ nom, contenu: readFileSync(new URL(nom, dossier), 'utf8') }));
const l = lire(fichiers);
const phases = (l.elements['phases.yaml'].donnees as Contenus['phases.yaml']).phases;
const scenarios = (l.elements['scenarios.yaml'].donnees as Contenus['scenarios.yaml']).scenarios;

test('chaque fichier de config/ se dessine, sans réglage oublié (E06-REQ-121, AD-100)', () => {
  assert.deepEqual(fichiers.map((f) => f.nom).sort(), Object.keys(FORMES).sort());
  for (const [nom, e] of Object.entries(l.elements)) assert.deepEqual([nom, e.erreur, e.inconnus], [nom, undefined, []]);
});

test('les noms de la maison remplacent les identifiants (E06-REQ-123)', () => {
  const cibles = scenarios.flatMap((s) => s.actions.map((a) => a.equipementId ?? a.groupeId!));
  for (const id of [...cibles, ...l.groupes.flatMap((g) => g.membres)]) assert.ok(l.noms.has(id), id);
  assert.equal(resume('pieces.yaml', l.elements['pieces.yaml']), '6 pièces');
  assert.equal(resume('mesures.yaml', l.elements['mesures.yaml']), '2 appareils');
  assert.equal(resume('nouveau.yaml', undefined), 'nouveau.yaml');
});

test('les valeurs masquées à distance se dessinent comme les autres (AD-30)', () => {
  const masques = fichiers.map((f) => ({ ...f, contenu: f.contenu.replace(/(uniqueid|endpoint|sujet): "?[^"}\s]+"?/g, '$1: masqué') }));
  for (const e of Object.values(lire(masques).elements)) assert.deepEqual([e.erreur, e.inconnus], [undefined, []]);
});

test('un fichier cassé ou incomplet se signale (E06-REQ-124)', () => {
  assert.ok(lireElement('pieces.yaml', 'pieces: [').erreur);
  assert.match(lireElement('pieces.yaml', 'pieces: [{ id: a, ordre: 1 }]').erreur!, /nom/);
  assert.match(lireElement('pieces.yaml', 'pieces: 3').erreur!, /liste/);
  assert.match(lireElement('mesures.yaml', '').erreur!, /lisible/);
});

test('un réglage, une valeur ou un fichier inconnu est signalé (E06-REQ-125)', () => {
  const piece = 'pieces: [{ id: a, nom: A, ordre: 1, etage: 2 }]';
  assert.deepEqual(lireElement('pieces.yaml', piece).inconnus, ['etage']);
  const tarif = lireElement('energie.yaml', 'tarifs: [{ depuis: "2026-01-01", kwhEur: 0.2 }]\nheuresCreuses: []');
  assert.deepEqual(tarif.inconnus, ['heuresCreuses']);
  const profil = lireElement('profils.yaml', 'profils: [{ id: a, sujet: b, couleur: vert, role: invite }]');
  assert.deepEqual(profil.inconnus, ['couleur : vert']);
  assert.deepEqual(lireElement('alarme.yaml', 'a: 1').inconnus, ['alarme.yaml']);
});

test('les scénarios se rangent dans la journée', () => {
  const colonnes = Object.fromEntries(scenarios.map((s) => [s.nom, s.quand.map((d) => place(d, phases).colonne)]));
  assert.deepEqual(colonnes['Lampes du soir'], ['soiree', 'presents']);
  assert.deepEqual(colonnes['Extinction du matin'], ['journee']);
  assert.deepEqual(colonnes['Extinction de 1 h'], ['nuit']);
  assert.deepEqual(colonnes['Extinction au départ'], ['absents']);
  assert.equal(place({ heure: '12:00' }, phases).colonne, 'journee');
  assert.equal(place({ heure: '22:30' }, phases).colonne, 'soiree');
  assert.equal(place({ lever: { hiver: -10, ete: 20 } }, phases).heure, 'Lever du soleil − 10 à 20 min');
  assert.equal(place({ bouton: 'x', appui: 'simple' }, phases).colonne, 'autre');
  assert.deepEqual([...new Set(scenarios.flatMap((s) => s.actions.map(famille)))].sort(), ['chauffage', 'lumieres', 'volets']);
});

test('la journée suit les heures du fichier, la Soirée au plus tard avant la Nuit', () => {
  const debut = (j: 'ouvre' | 'repos', saison: 'hiver' | 'ete') => journee(phases, j, saison).filter((t) => t.de > 0).map((t) => `${t.cle} ${heure(t.de)}`);
  assert.deepEqual(debut('ouvre', 'hiver'), ['petit_matin 7 h', 'reveil 7 h 45', 'journee 8 h 05', 'soiree 16 h 56', 'nuit 23 h']);
  assert.equal(debut('repos', 'ete')[3], 'soiree 22 h 43');
  const tardif = phases.map((p) => (p.coucher ? { ...p, coucher: { hiver: 0, ete: 90 } } : p));
  assert.equal(journee(tardif, 'ouvre', 'ete').find((t) => t.cle === 'soiree')!.de, 22 * 60 + 45);
  assert.deepEqual(journee([], 'ouvre', 'ete'), []);
});

test('les textes se lisent', () => {
  assert.equal(valeur({ position: 0 }), 'fermés');
  assert.equal(valeur({ position: 100 }), 'ouverts');
  assert.equal(valeur({ position: 10 }), 'ouverts à 10 %');
  assert.equal(valeur({ marche: false }), 'éteintes');
  assert.equal(valeur({ niveau: 20 }), '20 %');
  assert.equal(valeur({ inverser: true }), 'bascule');
  assert.deepEqual(conditions({ presence: 'presents', phases: ['soiree', 'nuit'], avant: '01:00' }, ['phases']), ['quelqu’un à la maison', 'avant 1 h']);
  assert.deepEqual([duree(30), duree(300), duree(7200), duree(604_800)], ['30 s', '5 min', '2 h', '7 j']);
  assert.equal(nomProfil({ alias: 'adulte-v', couleur: 'jaune', role: 'invite' }, 0), 'Adulte V');
  assert.equal(nomProfil({ couleur: 'jaune', role: 'invite' }, 1), 'Profil 2');
  assert.equal(dateEcrite('2024-09-01'), '1er septembre 2024');
  const tarifs = [{ depuis: 'a', kwhEur: 0.2 }, { depuis: 'b', kwhEur: 0.19 }];
  assert.equal(pourcent(variation(tarifs, 1)!), '−5,0 %');
  assert.equal(variation(tarifs, 0), null);
});
