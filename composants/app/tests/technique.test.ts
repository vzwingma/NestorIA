import assert from 'node:assert/strict';
import { test } from 'node:test';
import { etatMaison } from '../src/domaine/etat.ts';
import { DROITE, envoisDe, equipementsDe, placeDeLaBase, etatTechnique, vuesTechniques } from '../src/domaine/technique.ts';
import type { Alerte, CarteZigbee, Equipement, MesureTechnique, Piece } from '../src/domaine/types.ts';
import { controle, COORDINATEUR, inconnus, liens, liensTraces, meilleurLien, places, titreCarte } from '../src/domaine/zigbee.ts';

const tablette = { width: 1200, height: 800 };
const telephone = { width: 915, height: 412 };

test('E06-REQ-50 : les vues techniques selon l’appareil et la voie', () => {
  assert.equal(vuesTechniques('admin', true, tablette, 'locale', undefined), true);
  assert.equal(vuesTechniques('admin', true, tablette, 'distante', true), true);
  assert.equal(vuesTechniques('admin', true, tablette, 'distante', false), false);
  assert.equal(vuesTechniques('admin', true, tablette, 'distante', undefined), false);
  assert.equal(vuesTechniques('admin', true, telephone, 'locale', true), false);
  assert.equal(vuesTechniques('admin', false, tablette, 'locale', true), false);
  for (const role of ['utilisateur', 'invite', null] as const) assert.equal(vuesTechniques(role, true, tablette, 'locale', true), false); // E06-REQ-89
});

const mesure = (cle: MesureTechnique['cle'], etat: MesureTechnique['etat'] = 'normale', plus: Partial<MesureTechnique> = {}) =>
  ({ cle, nom: cle, etat, ...plus }) as MesureTechnique;

test('E06-REQ-20 : un NAS injoignable est en panne ; la clé sans place est à part', () => {
  const e = etatTechnique([mesure('nas', 'injoignable'), mesure('mosquitto'), { cle: 'neuf', nom: 'Neuf' } as unknown as MesureTechnique], [], [], '0.1.0');
  assert.equal(e.composants.get('nas')?.niveau, 'panne');
  assert.equal(e.composants.get('hub')?.resume, '0.1.0');
  assert.deepEqual(e.autres.map((c) => c.id), ['neuf']);
  assert.equal(e.composants.has('tydom'), false);
  assert.deepEqual(e.bilan, { pannes: 1, surveiller: 0 });
});

test('AD-23 : la Freebox en panne laisse le NAS sans nouvelles, comptée une fois', () => {
  const e = etatTechnique([mesure('freebox', 'injoignable'), mesure('nas', 'injoignable')], [], [], undefined);
  assert.equal(e.composants.get('nas')?.niveau, 'sans');
  assert.equal(e.bilan.pannes, 1);
});

test('AD-22 : une alerte sans cible va au hub, une cible inconnue reste listée', () => {
  const alertes = [
    { message: 'Sauvegarde en échec', gravite: 'alerte', ouverteLe: '2026-12-25T00:00:00Z' },
    { message: 'Autre', gravite: 'erreur', ouverteLe: '2026-12-25T00:00:00Z', cible: { genre: 'mesure', id: 'neuf' } },
  ] as unknown as Alerte[];
  const e = etatTechnique([], alertes, [] as Equipement[], '0.1.0');
  assert.equal(e.composants.get('hub')?.niveau, 'surveiller');
  assert.deepEqual(e.soucis.map((s) => s.id), ['neuf', 'hub']);
});

test('AD-24 : une passerelle liste ses équipements, ceux qui ne vont pas d’abord', () => {
  const eq = (id: string, type: string, etat: object, plus: object = {}) =>
    ({ id, nom: id, type, etat, protocole: 'deconz', capacites: ['niveau'], disponibilite: 'disponible', ...plus }) as unknown as Equipement;
  const tous = [
    eq('lampe', 'lumiere', { marche: true, niveau: 40 }),
    eq('murale', 'lumiere', { marche: true }, { disponibilite: 'injoignable' }),
    eq('climat', 'capteur_climat', { temperature: 20.5, humidite: 54.6 }),
    eq('porte', 'capteur_ouverture', { ouvert: false }),
    eq('bouton', 'bouton', {}),
    eq('muette', 'prise', { marche: true }, { disponibilite: 'injoignable' }),
    eq('volet', 'volet', { position: 90, ouvert: true }, { protocole: 'tydom' }),
    eq('chauffage', 'thermostat', { temperature: 19.5, consigne: 20 }, { protocole: 'tydom' }),
  ];
  const lire = (cle: string, mesures: MesureTechnique[] = []) =>
    equipementsDe(cle, tous, etatMaison(tous, [], mesures, new Set(['murale']))).map((l) => `${l.constat.nom} : ${l.constat.texte}`);
  assert.deepEqual(lire('deconz'), [
    "muette : Injoignable, pas encore d'alerte",
    'murale : Coupée au mur',
    'lampe : Répond · Allumée, 40 %',
    'climat : Répond · 20,5°, humidité 55 %',
    'porte : Répond · Fermée',
    'bouton : Répond',
  ]);
  assert.deepEqual(lire('tydom'), ['volet : Répond · Ouvert à 90 %', 'chauffage : Répond · 19,5°, consigne 20°']);
  assert.deepEqual(lire('tydom', [mesure('tydom', 'injoignable')]), ['volet : Sans nouvelles', 'chauffage : Sans nouvelles']);
  assert.deepEqual(lire('nas'), []);
});

const pieces = [{ id: 'p', nom: 'Salon', plan: { x: 0, y: 0, largeur: 50, hauteur: 100 } }] as unknown as Piece[];
const carte = {
  coordinateur: { pieceId: 'p', plan: { x: 20, y: 20 } },
  pieces: [{ pieceId: 'p', equipements: [
    { equipementId: 'a', disponibilite: 'disponible', plan: { x: 50, y: 50 } },
    { equipementId: 'b', disponibilite: 'injoignable' },
  ] }],
  maillage: {
    noeuds: [
      { id: 'n0', genre: 'coordinateur' },
      { id: 'n1', genre: 'equipement', equipementId: 'a' },
      { id: 'n2', genre: 'equipement', equipementId: 'b' },
      { id: 'inconnu-1', genre: 'inconnu' },
    ],
    liens: [
      { source: 'n1', cible: 'n0', lqi: 100 }, { source: 'n0', cible: 'n1', lqi: 200 },
      { source: 'n1', cible: 'n2', lqi: 90 }, { source: 'inconnu-1', cible: 'n1', lqi: 255 },
    ],
  },
} as unknown as CarteZigbee;

test('E06-REQ-21 : places, meilleur lien et équipement sans place', () => {
  const p = places(carte, pieces);
  assert.deepEqual(p.get('a'), { x: 25, y: 50 });
  assert.deepEqual(p.get(COORDINATEUR), { x: 10, y: 20 });
  assert.notDeepEqual(p.get('b'), p.get('a'));
  const tous = liens(carte);
  assert.equal(tous.length, 2);
  assert.equal(meilleurLien(tous, 'a'), 200);
  assert.equal(meilleurLien(tous, 'c'), undefined);
  assert.equal(liensTraces(tous, '').length, 2);
  assert.equal(liensTraces(tous, 'b').length, 1);
  assert.deepEqual(inconnus(carte), ['inconnu-1']);
  assert.equal(titreCarte(carte), '1 équipement Zigbee sur 2 répond');
  assert.deepEqual(liens({ pieces: [] }), []);
});

test('AD-25 : un trait qui passerait sur un équipement est courbé', () => {
  const a = { x: 0, y: 0 };
  const b = { x: 100, y: 0 };
  assert.ok(controle(a, b, [{ x: 50, y: 2 }], 10));
  assert.equal(controle(a, b, [{ x: 50, y: 40 }], 10), null);
});

test('le Linky a sa place, et dit quand son relevé est à jour (E08 AD-7)', () => {
  const lire = (plus: Partial<MesureTechnique> = {}) =>
    etatTechnique([mesure('linky', 'normale', plus)], [], [], undefined);
  assert.equal(lire().composants.get('linky')?.resume, 'Premier relevé attendu');
  assert.equal(lire({ misAJour: '2027-01-01T08:40:00Z' }).composants.get('linky')?.resume, 'Relevé à jour');
  assert.deepEqual(lire().autres, []);
  assert.deepEqual(DROITE, ['nas', 'tydom', 'linky']);
});

test('E06-REQ-127 : la place prise dans MongoDB, en Mo et en part de l’offre', () => {
  const base = { utiliseOctets: 460_225, offertsOctets: 512 * 2 ** 20, releveLe: '2027-01-01T21:05:00Z' };
  assert.deepEqual(placeDeLaBase(base), { utilise: '0,44 Mo', offerts: '512 Mo', part: 460_225 / (512 * 2 ** 20), pourcent: '0,1 %' });
  assert.equal(placeDeLaBase({ ...base, utiliseOctets: 600 * 2 ** 20 }).part, 1);
});

test('E06-REQ-127 : le dernier envoi et les mesures en attente, pour l’historique seul', () => {
  const heure = () => 'à 22:05';
  const h = (plus: Partial<MesureTechnique>) => envoisDe(mesure('historique', 'normale', plus), heure);
  assert.deepEqual(h({ misAJour: '2027-01-01T21:05:00Z', enAttente: 0 }), ['Dernier envoi : à 22:05', 'Aucune mesure en attente']);
  assert.deepEqual(h({ enAttente: 1 }), ['1 mesure en attente d\'envoi']);
  assert.deepEqual(h({ enAttente: 12 }), ['12 mesures en attente d\'envoi']);
  assert.deepEqual(h({}), []);
  assert.deepEqual(envoisDe(mesure('linky', 'normale', { misAJour: '2027-01-01T21:05:00Z' }), heure), []);
});
