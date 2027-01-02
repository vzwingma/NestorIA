import assert from 'node:assert/strict';
import { test } from 'node:test';
import { lireCode } from '../src/domaine/appairage.ts';
import { estMixte, etatEquipement, etatGroupe, filtrer, joignables, groupesDe, phraseMiseAJour, resumePiece, versionLisible } from '../src/domaine/affichage.ts';
import { phraseDeRefus } from '../src/domaine/refus.ts';
import { lattesPleines, sensDe, tirer } from '../src/domaine/volet.ts';

const lumiere = (etat: object, plus: object = {}) =>
  ({ id: 'l', pieceId: 'p', type: 'lumiere', capacites: ['marche', 'niveau'], disponibilite: 'disponible', etat, ...plus }) as never;

test('refus traduits', () => {
  assert.equal(phraseDeRefus(409, 'remplacee'), null);
  assert.match(phraseDeRefus(504, 'sans_accuse')!, /pas répondu/);
  assert.match(phraseDeRefus(503, 'injoignable')!, /injoignable/);
  assert.match(phraseDeRefus(403, 'role_insuffisant')!, /profil/);
  assert.ok(phraseDeRefus(500, 'motif_futur'));
});

test('lecture du QR code', () => {
  assert.deepEqual(lireCode('nestor-ia:1:aa.bb.cc'), { genre: 'jeton', valeur: 'aa.bb.cc' });
  assert.deepEqual(lireCode(' aa.bb.cc \n'), { genre: 'jeton', valeur: 'aa.bb.cc' });
  for (const code of ['https://exemple.org', 'nestor-ia:3:aa.bb.cc', 'nestor-ia:1:', '']) assert.equal(lireCode(code), null);
});

test('volet tiré : au pour cent près sous 25 %, tous les 5 % au-dessus', () => {
  // Départ fermé : 2 % de la hauteur valent 1 % d'ouverture.
  assert.deepEqual([0.1, 0.14, 0.2, 0.5].map((h) => tirer(0, h)), [5, 7, 10, 25]);
  assert.deepEqual([0.52, 0.56, 0.75, 1.25, 2].map((h) => tirer(0, h)), [25, 30, 50, 100, 100]);
  assert.deepEqual([-0.2, -0.75, -0.89, -1.25, -3].map((h) => tirer(100, h)), [80, 25, 18, 0, 0]);
  assert.equal(tirer(10, -0.06), 7);
});

test('états écrits en toutes lettres', () => {
  assert.equal(etatEquipement(lumiere({}), false), 'Inconnu');
  assert.equal(etatEquipement(lumiere({ marche: true, niveau: 40 }), false), 'Allumée, 40 %');
  assert.equal(etatEquipement(lumiere({ marche: true }), true), 'Coupée au mur');
  assert.equal(etatEquipement(lumiere({}, { disponibilite: 'injoignable' }), false), 'Injoignable');
});

test('champs et types inconnus acceptés', () => {
  const equipements = [{ id: 'x', pieceId: 'p', type: 'sirene', disponibilite: 'disponible', etat: { nouveau: 1 }, plus: true }] as never;
  assert.deepEqual(resumePiece({ id: 'p', nom: 'P', ordre: 1 }, { equipements, alertes: [] }), []);
  const alertes = [{ etat: 'ouverte', type: 'futur' }, { etat: 'ouverte', gravite: 'alerte' }, { etat: 'resolue', gravite: 'erreur' }] as never;
  const coches = [['erreurs'], ['alertes'], ['terminees'], ['erreurs', 'alertes'], ['terminees', 'erreurs', 'alertes'], []];
  assert.deepEqual(coches.map((f) => filtrer(alertes, f as never).length), [1, 1, 1, 2, 3, 0]);
});

test('version du hub', () => {
  assert.equal(versionLisible('0.1.0-20261223-a0f63a65'), 'Hub 0.1.0 du 23/12/2026');
  assert.equal(versionLisible('0.1.0-20261223-a0f63a65', true), 'Hub 0.1.0 du 23/12/2026 (a0f63a65)');
  assert.equal(versionLisible('1.1.0-dev-20270102-3a14ec48', true), 'Hub 1.1.0-dev du 02/01/2027 (3a14ec48)');
  assert.equal(versionLisible('dev'), 'Hub dev');
});

test('volet en route : cible et dernière position reçue', () => {
  const volet = { type: 'volet', disponibilite: 'disponible', etat: { position: 100 }, mouvement: { cible: 40 } } as never;
  assert.equal(etatEquipement(volet, false), 'Vers 40 %');
});

test('groupes de la pièce et autres groupes, « Tous les volets » toujours dans la maison', () => {
  const equipements = [{ id: 'a', pieceId: 'salon' }, { id: 'b', pieceId: 'bebe' }, { id: 'c', pieceId: 'nous' }] as never;
  const g = (alias: string, ...equipementIds: string[]) => ({ alias, equipementIds });
  const groupes = [g('lumieres-salon', 'a'), g('volets-chambres', 'b', 'c'), g('toutes-lumieres', 'a', 'b'), g('tous-volets', 'a', 'b')] as never;
  const { ici, autres } = groupesDe(groupes, equipements, 'bebe');
  assert.deepEqual([ici.map((x) => x.alias), autres.map((x) => x.alias)], [['volets-chambres'], ['lumieres-salon', 'tous-volets']]);
});

test('case du plan : les pannes ne sont pas écrites', () => {
  const equipements = [{ pieceId: 'p', type: 'volet', disponibilite: 'injoignable', etat: { ouvert: false } }] as never;
  assert.deepEqual(resumePiece({ id: 'p', nom: 'P', ordre: 1 }, { equipements, alertes: [] }).map((f) => f.texte), ['Volets fermés']);
});

test('case du plan : une température peu fiable se remarque (E06-REQ-86)', () => {
  const piece = { id: 'p', nom: 'P', ordre: 1, mesure: { equipementId: 'c', temperature: 20.31 } };
  const fait = (disponibilite: string) => resumePiece(piece, { equipements: [{ id: 'c', disponibilite }] as never, alertes: [] })[0];
  assert.deepEqual([fait('injoignable').texte, fait('injoignable').court, fait('injoignable').douteuse], ['20,31°, mesure peu fiable', '20,31°', true]);
  assert.deepEqual([fait('disponible').texte, fait('disponible').douteuse], ['20,31°', false]);
});

test('icône de volet : lattes selon la position et le mouvement', () => {
  const pleines = (p?: number, mixte = false) => lattesPleines(p, mixte).filter(Boolean).length;
  assert.deepEqual([pleines(0), pleines(30), pleines(70), pleines(100), pleines(undefined)], [3, 2, 1, 0, 3]);
  assert.deepEqual(lattesPleines(100, true), [true, false, true]);
  // En descendant, les lattes se remplissent ; en montant, elles se vident.
  assert.deepEqual(lattesPleines(100, false, { sens: 'ferme', pas: 1 }), [true, false, false]);
  assert.deepEqual(lattesPleines(0, false, { sens: 'ouvre', pas: 1 }), [true, true, false]);
  assert.equal(sensDe(100, 0), 'ouvre');
  assert.equal(sensDe(0, undefined), 'ferme');
});

test('mise à jour en cours : l’heure de l’état affiché, et son jour s’il est passé', () => { // E06-REQ-117
  const midi = new Date(2026, 11, 31, 12, 0);
  assert.equal(phraseMiseAJour(new Date(2026, 11, 31, 8, 32).toISOString(), midi), 'Mise à jour… État de 08:32');
  assert.equal(phraseMiseAJour(new Date(2026, 11, 30, 22, 5).toISOString(), midi), 'Mise à jour… État du 30/12 à 22:05');
});

test('groupe mixte écrit, avec ses seuls membres disponibles (E06-REQ-112, 114)', () => {
  const equipements = [
    { id: 'a', etat: { ouvert: true, marche: true } }, { id: 'b', etat: { ouvert: false, marche: false } }, { id: 'c', etat: {} },
  ] as never;
  const groupe = (famille: string, etat: object) => ({ famille, etat, equipementIds: ['a', 'b', 'c'], indisponibles: ['c'] }) as never;
  const binaire = (mixte: boolean, valeur = true) => ({ mixte, valeur });
  const cas = [
    groupe('volets', { ouvert: binaire(true), position: { mixte: true, min: 0, max: 90 } }),
    groupe('volets', { ouvert: binaire(false), position: { mixte: true, min: 10, max: 90 } }),
    groupe('volets', { ouvert: binaire(false), position: { mixte: false, valeur: 100 } }),
    groupe('lumieres', { marche: binaire(true) }),
    groupe('lumieres', {}),
  ];
  assert.deepEqual(cas.map((g) => etatGroupe(g, equipements)), [
    'Mixte : 1 ouvert sur 2', 'Mixte : de 10 à 90 %', 'Ouverts', 'Mixte : 1 allumée sur 2', 'Inconnu',
  ]);
  assert.deepEqual(cas.map(estMixte), [true, true, false, true, false]);
  assert.equal(joignables(cas[0], equipements).length, 2);

  // À 1 % près, les volets sont à la même position (VinZ & Caro, 02/01/2027).
  const volets = (ouvertMixte: boolean, min: number, max: number) =>
    groupe('volets', { ouvert: { valeur: true, mixte: ouvertMixte }, position: { mixte: true, min, max } });
  const proches = [volets(false, 19, 20), volets(true, 0, 1), volets(false, 18, 20)];
  assert.deepEqual(proches.map((g) => etatGroupe(g, equipements)), ['Ouverts', 'Ouverts', 'Mixte : de 18 à 20 %']);
  assert.deepEqual(proches.map(estMixte), [false, false, true]);
});
