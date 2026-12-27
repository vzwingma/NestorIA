import assert from 'node:assert/strict';
import { test } from 'node:test';
import { borner, cadran, etatChauffage, lire, phraseReglage, placeSurArc, pointSurArc, prochainReglage, releve, sansSuite, valeurAuDoigt } from '../src/domaine/chauffage.ts';
import { suiteRappels } from '../src/domaine/affichage.ts';
import { Envoi } from '../src/domaine/envoi.ts';
import { phraseDeRefus } from '../src/domaine/refus.ts';

const limites = { min: 10, max: 30, pas: 0.5, horsGel: 10 };
const thermostat = (etat: object, demande?: number) =>
  ({ id: 't', disponibilite: 'disponible', etat, demande: demande === undefined ? undefined : { valeur: demande } }) as never;

test('les valeurs suivent les limites du hub (E06-REQ-80)', () => {
  assert.equal(borner(40, limites), 30);
  assert.equal(borner(19.3, limites), 19.5);
  assert.equal(borner(5, { ...limites, min: 12, max: 25 }), 12);
  assert.equal(placeSurArc(20, limites), 0.5);
  // Haut de l'arc au milieu de la course.
  const haut = pointSurArc(0.5, 100, 100);
  assert.equal(Math.round(haut.x), 100);
  assert.equal(Math.round(haut.y), 0);
  assert.equal(valeurAuDoigt(0, -1, limites), 20);
  // Dans le creux du bas : le bout le plus proche.
  assert.equal(valeurAuDoigt(-0.1, 1, limites), 10);
  assert.equal(valeurAuDoigt(0.1, 1, limites), 30);
});

test('le cadran dit d\'où vient la valeur (E06-REQ-78, 79)', () => {
  assert.deepEqual(cadran(thermostat({ consigne: 21 }), 19.5, null), { titre: 'À envoyer', valeur: 19.5, phrase: '' });
  assert.match(cadran(thermostat({ consigne: 21 }, 19.5), null, null).phrase, /réglé sur 21°/);
  assert.equal(cadran(thermostat({ consigne: 21 }, 19.5), null, null).titre, 'Demandée');
  assert.equal(cadran(thermostat({ consigne: 21 }), null, null).phrase, 'Consigne confirmée par le thermostat');
  assert.equal(cadran(thermostat({ consigne: 21 }), null, 19.5).phrase, "Le thermostat n'a pas confirmé 19,5°. Il reste réglé sur 21°.");
  assert.equal(cadran(thermostat({ consigne: 19.5 }), null, 19.5).phrase, 'Consigne confirmée par le thermostat');
});

test('une demande sans confirmation (E06-REQ-79)', () => {
  const suivie = { valeur: 19.5, depuis: new Date(0).toISOString() };
  assert.equal(sansSuite(suivie, thermostat({ consigne: 21 }), 300_000), 19.5);
  assert.equal(sansSuite(suivie, thermostat({ consigne: 19.5 }), 300_000), null);
  assert.equal(sansSuite(suivie, thermostat({ consigne: 21 }, 19.5), 300_000), null);
  // Revenu bien plus tard : un autre réglage a pu passer depuis.
  assert.equal(sansSuite(suivie, thermostat({ consigne: 17 }), 3_600_000), null);
});

test('la tuile du Salon (AD-51)', () => {
  assert.equal(etatChauffage(thermostat({ consigne: 21 })), '21°');
  assert.equal(etatChauffage(thermostat({ consigne: 21 }, 19.5)), '21°, 19,5° demandés');
  assert.equal(etatChauffage(thermostat({ consigne: 21, regime: 'arret' })), 'Arrêté');
});

test('le prochain réglage automatique (E06-REQ-81)', () => {
  const scenario = (etat: string, prevueLe: string | undefined, valeurRetenue?: number) =>
    ({ etat, prochaine: prevueLe ? { prevueLe } : undefined, actions: [{ equipementId: 't', valeurRetenue }] }) as never;
  const maintenant = new Date(2026, 0, 10, 20, 0);
  const soir = new Date(2026, 0, 10, 23, 0).toISOString();
  const matin = new Date(2026, 0, 11, 5, 30).toISOString();
  const r = prochainReglage([scenario('actif', matin, 17), scenario('actif', soir, 19), scenario('inactif', soir, 12), scenario('actif', soir)], 't');
  assert.equal(phraseReglage(r!, maintenant), 'Réglage automatique à 23:00 : 19°');
  assert.equal(phraseReglage({ heure: matin, valeur: 17 }, maintenant), 'Réglage automatique demain à 05:30 : 17°');
  assert.equal(prochainReglage([scenario('actif', undefined, 19)], 't'), null);
  assert.equal(prochainReglage([], 't'), null);
});

test('les mesures des pièces, et celles à ne pas croire (E06-REQ-86)', () => {
  const maintenant = Date.parse('2026-01-10T12:00:00Z');
  const piece = (mesure?: object) => ({ id: 'p', nom: 'Salon', mesure }) as never;
  const maison = (capteur: object, ...alertes: object[]) => ({ equipements: [{ id: 'c', disponibilite: 'disponible', ...capteur }], alertes }) as never;
  const lue = (...m: Parameters<typeof maison>) => releve(piece({ equipementId: 'c', temperature: 21.2, humidite: 45.4 }), maison(...m), maintenant)!;
  assert.equal(releve(piece(), maison({}), maintenant), null);
  const vide = releve(piece({ equipementId: 'c' }), maison({ disponibilite: 'injoignable' }), maintenant)!;
  assert.deepEqual([lire(vide), vide.douteuse], ['Inconnu', false]);
  assert.equal(lire(lue({ misAJour: '2026-01-09T12:00:00Z' })), '21,2°, Humidité 45 %');
  assert.equal(lire(lue({ disponibilite: 'injoignable' })), '21,2°, Humidité 45 %, mesure peu fiable');
  const alerte = (type: string, etat = 'ouverte', id = 'c') => ({ type, etat, cible: { genre: 'equipement', id } });
  // Muet : la passerelle le dit pourtant joignable.
  assert.equal(lue({}, alerte('equipement_muet')).douteuse, true);
  assert.equal(lue({}, alerte('equipement_muet', 'resolue'), alerte('equipement_muet', 'ouverte', 'x'), alerte('pile_faible')).douteuse, false);
  // Un invité ne reçoit pas les alertes : 24 heures sans nouvelles suffisent.
  assert.equal(lue({ misAJour: '2026-01-09T11:59:59Z' }).douteuse, true);
});

test('le bouton « Laisser ouvert » (E06-REQ-33, 83)', () => {
  const alerte = (rappels?: object, etat = 'ouverte') => ({ type: 'ouverture_oubliee', etat, rappels }) as never;
  assert.deepEqual(suiteRappels(alerte({ nombre: 0, prochainLe: 'x' })), { bouton: true });
  assert.deepEqual(suiteRappels(alerte({ nombre: 1, arretesLe: 'x' })), { texte: "Rappels arrêtés jusqu'à la fermeture" });
  assert.deepEqual(suiteRappels(alerte({ nombre: 2 })), { texte: 'Dernier rappel envoyé' });
  assert.equal(suiteRappels(alerte({ nombre: 2 }, 'resolue')), null);
  assert.equal(phraseDeRefus(409, 'alerte_resolue'), 'Déjà refermé.');
});

const attendre = (ms: number) => new Promise((r) => setTimeout(r, ms));

test('un réglage terminé, une seule commande (E06-REQ-77)', async () => {
  const envois: number[] = [];
  let repondre = () => {};
  let montree: number | null = null;
  const envoi = new Envoi(
    (v) => new Promise<void>((r) => { envois.push(v); repondre = r; }),
    (v) => { montree = v; },
    20,
  );
  for (const v of [20.5, 21, 21.5]) envoi.choisir(v);
  await attendre(40);
  assert.deepEqual(envois, [21.5]);
  // Pendant l'envoi : seule la dernière valeur part, après la réponse.
  envoi.choisir(22, true);
  envoi.choisir(23, true);
  assert.deepEqual(envois, [21.5]);
  repondre();
  await attendre(0);
  assert.deepEqual(envois, [21.5, 23]);
  repondre();
  await attendre(0);
  assert.equal(montree, null);
  // L'onglet quitté avant la seconde envoie la valeur affichée.
  envoi.choisir(19);
  envoi.vider();
  assert.deepEqual(envois, [21.5, 23, 19]);
  repondre();
  await attendre(40);
  envoi.vider();
  assert.equal(envois.length, 3);
});
