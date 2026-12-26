import assert from 'node:assert/strict';
import { test } from 'node:test';
import { lignesDuJournal, type Contexte } from '../src/domaine/journal.ts';
import type { EntreeJournal, Equipement, Groupe } from '../src/domaine/types.ts';

const maintenant = new Date(2026, 11, 25, 19, 0);
const contexte: Contexte = {
  equipements: [{ id: 'l1', nom: 'Lumière Salon' }, { id: 'v1', nom: 'Volet Nous' }, { id: 't1', nom: 'Chauffage' }, { id: 'f1', nom: 'Fenêtre A' }] as Equipement[],
  groupes: [{ id: 'g1', nom: 'Lumières Salon' }] as Groupe[],
  scenarios: new Map([['s1', 'Lampes du soir']]),
  alias: 'adulte-v',
  maintenant,
};
const entree = (plus: Partial<EntreeJournal> = {}): EntreeJournal => ({
  heure: new Date(2026, 11, 25, 18, 52).toISOString(), type: 'commande', nature: 'humain', action: 'commande', resultat: 'succes',
  auteur: { alias: 'adulte-v', role: 'admin' }, origine: { canal: 'distante' }, ...plus,
});
const regle: Partial<EntreeJournal> = { nature: 'regle', origine: { canal: 'regle' }, scenarioId: 's1', auteur: undefined };
const ligne = (plus: Partial<EntreeJournal>, c = contexte) => lignesDuJournal([entree(plus)], c)[0];

test('E06-REQ-98 : chaque demande est une phrase avec les noms de la maison', () => {
  const titres: [Partial<EntreeJournal>, string][] = [
    [{ equipementId: 'l1', capacite: 'marche', valeur: true }, 'Lumière Salon : allumée'],
    [{ equipementId: 'l1', capacite: 'marche', valeur: false }, 'Lumière Salon : éteinte'],
    [{ equipementId: 'l1', capacite: 'niveau', valeur: 40 }, 'Lumière Salon : à 40 %'],
    [{ equipementId: 'v1', capacite: 'ouvert', valeur: false }, 'Volet Nous : fermé'],
    [{ equipementId: 't1', capacite: 'consigne', valeur: 19.5 }, 'Chauffage : 19,5 °C'],
    [{ action: 'commande_groupe', groupeId: 'g1', capacite: 'marche', valeur: true }, 'Lumières Salon : allumées'],
    [{ action: 'mode', valeur: 'vacances' }, 'Mode : Vacances'],
    [{ action: 'ete', valeur: 'inactif' }, 'Été : non'],
    [{ action: 'etat_scenario', scenarioId: 's1', valeur: 'inactif' }, 'Lampes du soir : désactivé'],
    [{ action: 'laisser_ouvert', equipementId: 'f1', valeur: 'arretes' }, 'Fenêtre A : rappels arrêtés'],
    [{ action: 'notifications', valeur: false }, 'Notifications d’un téléphone : coupées'],
    [{ type: 'securite', action: 'invite_cree', valeur: 'i1' }, 'Accès invité : créé'],
    [{ type: 'securite', action: 'invite_relie', auteur: { role: 'invite' } }, 'Accès invité : utilisé'],
    [{ action: 'releve_maillage' }, 'Relevé Zigbee : demandé'],
  ];
  for (const [plus, attendu] of titres) assert.equal(ligne(plus).titre, attendu);
  assert.deepEqual(ligne({ equipementId: 'l1' }).detail, 'Vous · à distance');
});

test('E06-REQ-98 : ce qui n’est pas connu s’écrit tel quel', () => {
  assert.equal(ligne({ action: 'nouvelle_action', capacite: 'x', valeur: 3 }).titre, 'nouvelle_action : x 3');
  assert.equal(ligne({ equipementId: 'parti', capacite: 'marche', valeur: true }).titre, 'parti : allumée');
  assert.equal(ligne({ equipementId: 'l1', resultat: 'echec', motif: 'motif_futur' }).titre, 'Lumière Salon : motif_futur');
});

test('E06-REQ-98 : un groupe ne fait qu’une ligne ; un membre en échec garde la sienne', () => {
  const g = { commandeId: 'c1', capacite: 'marche', valeur: true };
  const lignes = lignesDuJournal([
    entree({ ...g, action: 'commande_groupe', groupeId: 'g1', resultat: 'echec', motif: 'membres_en_echec' }),
    entree({ ...g, equipementId: 'l1', resultat: 'echec', motif: 'sans_accuse' }),
    entree({ ...g, equipementId: 'v1' }),
    entree({ commandeId: 'c2', equipementId: 'l1', capacite: 'marche', valeur: true }),
  ], contexte);
  assert.deepEqual(lignes.map((l) => l.titre), [
    'Lumières Salon : un équipement au moins n’a pas suivi', 'Lumière Salon : pas de réponse', 'Lumière Salon : allumée',
  ]);
  assert.equal(lignes[0].detail, 'Vous · à distance · demandé : allumées · 2 équipements');
  assert.deepEqual(lignes.map((l) => l.echec), [true, true, false]);
  assert.equal(new Set(lignes.map((l) => l.cle)).size, 3);
});

test('E06-REQ-98 : scénarios, refus et auteurs', () => {
  const fait = ligne({ ...regle, type: 'scenario', action: 'execution', valeur: 4, prevueLe: new Date(2026, 11, 25, 18, 30).toISOString() });
  assert.equal(fait.titre, 'Lampes du soir : exécuté');
  assert.equal(fait.detail, 'Scénario · prévu à 18:30 · 4 équipements');
  assert.equal(fait.filtre, 'scenarios');
  const commande = ligne({ ...regle, equipementId: 'l1', capacite: 'marche', valeur: true });
  assert.equal(commande.detail, 'Scénario « Lampes du soir »');
  assert.equal(commande.filtre, 'scenarios');
  assert.equal(ligne({ ...regle, type: 'scenario', action: 'execution', resultat: 'refus', motif: 'conditions_non_remplies' }).filtre, 'refus');
  const refus = ligne({ type: 'securite', auteur: undefined, action: 'requete_refusee GET /api/v1/x', resultat: 'refus', motif: 'hors_perimetre_distant' });
  assert.equal(refus.titre, 'Demande refusée');
  assert.equal(refus.detail, 'Inconnu · à distance · fermé à distance · GET /api/v1/x');
  assert.equal(refus.filtre, 'refus');
  assert.equal(ligne({ type: 'securite', action: 'invite_retire' }).filtre, 'commandes');
  assert.equal(ligne({ auteur: { alias: 'adulte-c', role: 'utilisateur' }, equipementId: 'l1' }).detail, 'adulte-c · à distance');
  assert.equal(ligne({ auteur: { role: 'invite' }, equipementId: 'l1' }).auteur, 'autre');
  assert.equal(ligne({ auteur: { role: 'admin' } }, { ...contexte, alias: '' }).auteur, 'autre');
});

test('les jours : aujourd’hui, hier, puis la date', () => {
  const jour = (j: number) => ligne({ heure: new Date(2026, 11, j, 8, 0).toISOString() }).jour;
  assert.deepEqual([jour(25), jour(24), jour(23)], ['Aujourd’hui', 'Hier', 'Le 23/12']);
});
