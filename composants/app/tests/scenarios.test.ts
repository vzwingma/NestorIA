import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  actionCourte, actionDetail, autres, conditions, delai, etatDe, lignesCarte, phasesProches, PHASES, placeDe, prochain, quand, titreSansHeure, type Scenario,
} from '../src/domaine/scenarios.ts';

process.env.TZ = 'Europe/Paris';
// Dimanche 27/12/2026, 20 h.
const maintenant = new Date('2026-12-27T20:00:00+01:00');
const le = (jour: number, heure: string) => `2026-12-${jour}T${heure}:00+01:00`;
const phases = [
  { valeur: 'petit_matin', debut: le(27, '07:00') },
  { valeur: 'reveil', debut: le(27, '07:45') },
  { valeur: 'journee', debut: le(27, '08:05') },
  { valeur: 'soiree', debut: le(27, '16:58') },
  { valeur: 'nuit', debut: le(27, '23:00') },
];
const scenario = (quandIl: object[], plus: object = {}) =>
  ({ id: 's', nom: 'S', etat: 'actif', quand: quandIl, actions: [], ...plus }) as unknown as Scenario;
const fait = (declencheur: string, prevueLe: string, resultat = 'succes', motif?: string) =>
  ({ derniere: { declencheur, prevueLe, heure: prevueLe, resultat, motif } });
const noms = new Map([['g', 'Toutes lumières'], ['e', 'Lumière TV G.'], ['v', 'Tous Volets']]);

test('un invité voit la phase en cours et la suivante', () => {
  const jour = PHASES.map((valeur) => ({ valeur, debut: '' }));
  assert.deepEqual(phasesProches('journee', jour), ['journee', 'soiree']);
  assert.deepEqual(phasesProches('nuit', jour), ['nuit', 'petit_matin']);
  assert.deepEqual(phasesProches('petit_matin', jour.filter((p) => p.valeur !== 'reveil')), ['petit_matin', 'journee']);
  assert.deepEqual(phasesProches('inconnue', jour), PHASES);
});

test('une place : la phase, l’heure dans le cycle ou le lever (AD-32)', () => {
  assert.equal(placeDe(scenario([{ phase: 'soiree' }, { presence: 'presents' }]), phases).phase, 'soiree');
  // 1 h et 3 h appartiennent à la Nuit du cycle, après 23 h.
  const une = placeDe(scenario([{ heure: '01:00' }]), phases);
  assert.deepEqual([une.phase, une.heure], ['nuit', '1 h 00']);
  assert.ok(une.rang > placeDe(scenario([{ phase: 'nuit' }]), phases).rang);
  const lever = { lever: { hiver: 30, ete: 30 } };
  assert.equal(placeDe(scenario([lever], fait('lever', le(27, '09:12'))), phases).phase, 'journee');
  assert.equal(placeDe(scenario([lever]), phases).phase, undefined);
  assert.equal(placeDe(scenario([{ presence: 'absents' }]), phases).phase, undefined);
  assert.equal(placeDe(scenario([{ phase: 'soiree' }]), []).phase, undefined);
});

test('cinq résultats en toutes lettres, puis à venir (E06-REQ-38)', () => {
  const textes = [
    ['succes'], ['echec', 'membres_en_echec'], ['echec', 'manque'], ['refus', 'conditions_non_remplies'],
  ].map(([r, motif]) => etatDe(scenario([{ phase: 'journee' }], fait('phase:journee', le(27, '08:05'), r, motif)), phases, maintenant).texte);
  textes.push(etatDe(scenario([{ phase: 'nuit' }], { prochaine: { declencheur: 'phase:nuit', prevueLe: le(27, '23:00') } }), phases, maintenant).texte);
  assert.equal(new Set(textes).size, 5);
  assert.deepEqual([textes[0], textes[4]], ['Fait', 'Prévu']);
  assert.equal(etatDe(scenario([], fait('heure:01:00', le(27, '09:00'), 'echec', 'motif_futur')), phases, maintenant).texte, 'Pas abouti');
});

test('le Petit matin du lundi, plus tôt, n’est pas celui du jour (AD-33)', () => {
  const s = scenario([{ phase: 'petit_matin' }], {
    ...fait('phase:petit_matin', le(27, '07:00')),
    prochaine: { declencheur: 'phase:petit_matin', prevueLe: le(28, '06:30') },
  });
  assert.equal(etatDe(s, phases, maintenant).texte, 'Fait');
});

test('désactivé, réactivé pour demain, jamais lancé, sans heure', () => {
  assert.equal(etatDe(scenario([{ heure: '01:00' }], { etat: 'inactif' }), phases, maintenant).texte, 'Désactivé');
  const demain = scenario([{ heure: '10:00' }], { prochaine: { declencheur: 'heure:10:00', prevueLe: le(28, '10:00') } });
  assert.equal(etatDe(demain, phases, maintenant).texte, 'Prochain : demain à 10 h 00');
  assert.equal(etatDe(scenario([{ presence: 'absents' }]), phases, maintenant).texte, 'Pas encore lancé');
  const depart = scenario([{ presence: 'absents' }], fait('presence:absents', le(26, '18:40')));
  assert.equal(etatDe(depart, phases, maintenant).texte, 'Dernière fois hier à 18 h 40, fait');
  assert.equal(titreSansHeure(depart, noms), 'Au départ');
});

test('actions, déclencheurs et conditions en clair', () => {
  const lampes = scenario([{ phase: 'soiree' }, { presence: 'presents' }], {
    si: { presence: 'presents', phases: ['soiree', 'nuit'], avant: '01:00' },
  });
  assert.equal(quand(lampes, noms), 'Au début de la Soirée, ou au retour');
  assert.equal(autres(lampes, noms), 'Aussi au retour, avant 1 h 00');
  assert.equal(conditions(lampes), 'Quelqu’un à la maison, pendant la Soirée ou la Nuit, avant 1 h 00');
  assert.equal(actionCourte({ groupeId: 'g', marche: false }, noms, false), 'Toutes lumières éteintes');
  assert.equal(actionCourte({ equipementId: 'e', niveau: 20 }, noms, false), 'Lumière TV G. à 20 %');
  assert.equal(actionCourte({ equipementId: 'e', marche: true }, noms, false), 'Lumière TV G. allumée');
  assert.equal(actionCourte({ groupeId: 'g', marche: false, seulementAllumees: true }, noms, false), 'Lumières encore allumées éteintes');
  const volets = { groupeId: 'v', position: 100, valeurRetenue: 100, variantes: [{ si: { ete: 'actif' }, position: 10 }] };
  assert.equal(actionCourte(volets, noms, false), 'Tous Volets à 100 %');
  assert.equal(actionCourte(volets, noms, true), 'Tous Volets, selon l’Été');
  assert.deepEqual(actionDetail(volets, noms), ['Tous Volets à 100 %, en ce moment', '10 % avec l’Été', 'Sinon 100 %']);
});

test('un vocabulaire inconnu est signalé (E06-REQ-58)', () => {
  assert.equal(actionCourte({ equipementId: 'e', sirene: true } as never, noms, false), 'Action non reconnue');
  assert.equal(quand(scenario([{ meteo: 'pluie' }]), noms), 'Déclencheur non reconnu');
  assert.equal(conditions(scenario([], { si: { meteo: 'pluie' } })), 'Condition non reconnue');
  assert.equal(conditions(scenario([], { si: { mode: 'invite' } })), 'Condition non reconnue');
  assert.equal(actionCourte({ groupeId: 'v', variantes: [{ si: { meteo: 'pluie' }, position: 1 }] } as never, noms, false), 'Action non reconnue');
  // Phase inconnue : aucune heure sur la carte d'un scénario à heure (E06-REQ-59).
  assert.equal(titreSansHeure(scenario([{ heure: '01:00' }]), noms), '');
});

test('le bandeau annonce le prochain', () => {
  const s = scenario([], { nom: 'Extinction du soir', prochaine: { declencheur: 'phase:nuit', prevueLe: le(27, '23:00') } });
  assert.equal(prochain([s], maintenant), 'Prochain : Extinction du soir, à 23 h 00');
  assert.equal(prochain([], maintenant), '');
});

test('le délai accompagne l’heure : à venir ou passé', () => {
  const prevu = scenario([{ phase: 'nuit' }], { prochaine: { declencheur: 'phase:nuit', prevueLe: le(27, '23:00') } });
  assert.equal(delai(prevu, etatDe(prevu, phases, maintenant), maintenant), 'dans 3 h 00');
  const passe = scenario([{ phase: 'soiree' }], fait('phase:soiree', le(27, '16:58')));
  assert.equal(delai(passe, etatDe(passe, phases, maintenant), maintenant), 'il y a 3 h 02');
  const ancien = scenario([{ presence: 'absents' }], fait('presence:absents', le(25, '12:00')));
  assert.equal(delai(ancien, etatDe(ancien, phases, maintenant), maintenant), 'il y a 2 j');
  const inactif = scenario([{ phase: 'nuit' }], { etat: 'inactif' });
  assert.equal(delai(inactif, etatDe(inactif, phases, maintenant), maintenant), '');
});

test('la carte montre les ordres envoyés ou prévus, et sinon « Aucune action » (E03 AD-53)', () => {
  const moment = { presence: 'absents', mode: 'vacances', ete: 'inactif' };
  const lire = (s: Scenario) => lignesCarte(s, etatDe(s, phases, maintenant), noms, moment).map((l) => l.texte);
  const regle = { actions: [{ equipementId: 'e', niveau: 20 }] };
  const passe = scenario([{ phase: 'journee' }], { ...regle, derniere: {
    declencheur: 'phase:journee', prevueLe: le(27, '08:05'), heure: le(27, '08:05'), resultat: 'echec', motif: 'membres_en_echec',
    actions: [{ groupeId: 'v', capacite: 'position', valeur: 20, echecs: ['e'] }],
  } });
  assert.deepEqual(lire(passe), ['Tous Volets à 20 %', 'Lumière TV G. n’a pas suivi']);
  const ecarte = scenario([{ phase: 'reveil' }], { ...regle, ...fait('phase:reveil', le(27, '07:45'), 'refus', 'conditions_non_remplies') });
  assert.deepEqual(lire(ecarte), ['Aucune action']);
  const prevu = (plus: object) =>
    scenario([{ phase: 'nuit' }], { ...regle, si: { presence: 'presents' }, prochaine: { declencheur: 'phase:nuit', prevueLe: le(27, '23:00'), ...plus } });
  assert.deepEqual(lire(prevu({ actions: [{ equipementId: 'e', capacite: 'niveau', valeur: 40 }] })), ['Lumière TV G. à 40 %']);
  assert.deepEqual(lire(prevu({ actions: [], motif: 'conditions_non_remplies' })), ['Rien ne partira : la maison est vide']);
  // Un hub qui ne donne pas les ordres : la règle reste.
  assert.deepEqual(lire(prevu({})), ['Lumière TV G. à 20 %']);
  assert.deepEqual(lire(scenario([{ phase: 'nuit' }], { ...regle, etat: 'inactif' })), ['Aucune action']);
});
