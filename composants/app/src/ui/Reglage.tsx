// Réglage d'une lumière ou d'un volet (appui long).
import { ScrollView, StyleSheet, Text, View } from 'react-native';
import { AmpouleARegler } from './AmpouleARegler';
import { Bouton, Feuille, Icone, s, type NomIcone } from './base';
import { IconeVolet } from './IconeVolet';
import { c } from '../theme';
import { etatEquipement, estMixte, estVolets, joignables, pluriel } from '../domaine/affichage';
import { sensDe } from '../domaine/volet';
import type { Equipement, Groupe } from '../domaine/types';
import { VoletATirer } from './VoletATirer';

export function ReglageLumiere({
  nom, etat, allumee, niveau, variable, accent, fermer, commander,
}: Readonly<{
  nom: string;
  etat: string;
  allumee: boolean;
  niveau?: number;
  variable: boolean;
  accent: string;
  fermer: () => void;
  commander: (capacite: 'marche' | 'niveau', valeur: boolean | number) => void;
}>) {
  return (
    <Feuille titre={nom} fermer={fermer}>
      <Text testID="etat-reglage" style={s.texte}>{etat}</Text>
      {variable && (
        <>
          <AmpouleARegler valeur={niveau ?? 0} allumee={allumee} accent={accent} choisir={(v) => commander('niveau', v)} />
          <View style={s.ligne}>
            {[10, 50, 100].map((v) => <Bouton key={v} large serre titre={`${v} %`} onPress={() => commander('niveau', v)} />)}
          </View>
        </>
      )}
      <Bouton titre={allumee ? 'Éteindre' : 'Allumer'} onPress={() => commander('marche', !allumee)} />
    </Feuille>
  );
}

export function ReglageVolet({
  nom, etat, position, accent, fermer, commander,
}: Readonly<{
  nom: string;
  etat: string;
  position?: number;
  accent: string;
  fermer: () => void;
  commander: (position: number) => void;
}>) {
  return (
    <Feuille titre={nom} fermer={fermer}>
      <Text testID="etat-reglage" style={s.texte}>{etat}</Text>
      <VoletATirer position={position ?? 0} accent={accent} choisir={commander} />
      <View style={s.ligne}>
        <Bouton large serre titre="Fermer" onPress={() => commander(0)} />
        <Bouton large serre titre="Entrouvrir" onPress={() => commander(10)} />
        <Bouton large serre titre="Ouvrir" onPress={() => commander(100)} />
      </View>
    </Feuille>
  );
}

const NOMS = { volets: ['volet', 'piloté'], lumieres: ['lumière', 'pilotée'], prises: ['prise', 'pilotée'] } as const;

/** Une lumière injoignable garde un état ancien : elle ne paraît pas allumée. */
const allumee = (e: Equipement) => !!e.etat.marche && e.disponibilite !== 'injoignable';

function iconeMembre(e: Equipement, coupee: boolean): NomIcone {
  if (coupee) return 'power-plug-off-outline';
  if (e.type === 'prise') return 'power-socket-fr';
  return allumee(e) ? 'lightbulb-on' : 'lightbulb-outline';
}

/** Les membres d'un groupe et leur état (E06-REQ-114). */
function Membres({ groupe: g, equipements, coupees, accent }: Readonly<{
  groupe: Groupe; equipements: Equipement[]; coupees: ReadonlySet<string>; accent: string;
}>) {
  const n = joignables(g, equipements).length;
  const [nom, pilote] = NOMS[g.famille];
  return (
    <View testID="membres" style={st.membres}>
      <Text style={[s.texte, { fontWeight: '700' }]}>{`${pluriel(n, nom)} ${pilote}${n > 1 ? 's' : ''}`}</Text>
      <ScrollView style={st.liste} contentContainerStyle={{ gap: 8 }}>
      {equipements.filter((e) => g.equipementIds.includes(e.id)).map((e) => {
        const coupee = coupees.has(e.id);
        const encre = coupee ? c.encreDouce : c.encre;
        return (
          <View key={e.id} style={st.membre}>
            {estVolets(g)
              ? <IconeVolet couleur={encre} position={e.etat.position} sens={e.mouvement && sensDe(e.mouvement.cible, e.etat.position)} />
              : <Icone name={iconeMembre(e, coupee)} size={22} color={allumee(e) ? accent : encre} />}
            <Text style={[s.texte, { flex: 1, color: encre }]}>{e.nom}</Text>
            <Text style={[s.texte, { color: encre }]}>{etatEquipement(e, coupee)}</Text>
          </View>
        );
      })}
      </ScrollView>
    </View>
  );
}

/** Moyenne des valeurs connues ; 0 sans aucune. */
function moyenne(valeurs: (number | undefined)[]) {
  const connues = valeurs.filter((v) => v !== undefined);
  return Math.round(connues.reduce((a, b) => a + b, 0) / Math.max(1, connues.length));
}

type Commander = (capacite: 'marche' | 'niveau' | 'position', valeur: boolean | number) => void;

/** La commande d'un seul volet, appliquée à tous. */
function CommandeVolets({ membres, mixte, accent, commander }: Readonly<{ membres: Equipement[]; mixte: boolean; accent: string; commander: Commander }>) {
  return (
    <>
      <VoletATirer position={moyenne(membres.map((e) => e.mouvement?.cible ?? e.etat.position))} mixte={mixte} accent={accent} choisir={(p) => commander('position', p)} />
      <View style={s.ligne}>
        <Bouton large serre titre="Tout fermer" onPress={() => commander('position', 0)} />
        <Bouton large serre titre="Tout entrouvrir" onPress={() => commander('position', 10)} />
        <Bouton large serre titre="Tout ouvrir" onPress={() => commander('position', 100)} />
      </View>
    </>
  );
}

function CommandeAllumage({ groupe: g, membres, accent, commander }: Readonly<{ groupe: Groupe; membres: Equipement[]; accent: string; commander: Commander }>) {
  const niveaux = membres.filter((e) => e.capacites.includes('niveau'));
  const differents = new Set(niveaux.map((e) => e.etat.niveau).filter((v) => v !== undefined)).size > 1 || !!g.etat.marche?.mixte;
  return (
    <>
      {g.capacites.includes('niveau') && (
        <>
          <AmpouleARegler valeur={moyenne(niveaux.map((e) => e.etat.niveau))} mixte={differents} allumee={!!g.etat.marche?.valeur} accent={accent}
            choisir={(v) => commander('niveau', v)} />
          <View style={s.ligne}>
            {[10, 50, 100].map((v) => <Bouton key={v} large serre titre={`${v} %`} onPress={() => commander('niveau', v)} />)}
          </View>
        </>
      )}
      <View style={s.ligne}>
        <Bouton large serre titre="Tout éteindre" onPress={() => commander('marche', false)} />
        <Bouton large serre titre="Tout allumer" onPress={() => commander('marche', true)} />
      </View>
    </>
  );
}

/** Panneau d'un groupe, piloté comme une unité (E06 AD-94). */
export function ReglageGroupe({ groupe: g, equipements, coupees, accent, fermer, commander }: Readonly<{
  groupe: Groupe; equipements: Equipement[]; coupees: ReadonlySet<string>; accent: string; fermer: () => void; commander: Commander;
}>) {
  const membres = joignables(g, equipements);
  return (
    <Feuille titre={g.nom} fermer={fermer}>
      <Membres groupe={g} equipements={equipements} coupees={coupees} accent={accent} />
      {estVolets(g)
        ? <CommandeVolets membres={membres} mixte={estMixte(g)} accent={accent} commander={commander} />
        : <CommandeAllumage groupe={g} membres={membres} accent={accent} commander={commander} />}
    </Feuille>
  );
}

const st = StyleSheet.create({
  liste: { flexGrow: 0, maxHeight: 150 },
  membres: { gap: 8, backgroundColor: c.fond, borderRadius: 12, padding: 12 },
  membre: { flexDirection: 'row', alignItems: 'center', gap: 10 },
});
