// Les fichiers chargés par le hub, en lecture seule (E06-REQ-22) : en images,
// et leur texte à un appui (E06 AD-100 à AD-102).
import { type ReactNode, useMemo, useState } from 'react';
import { Platform, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { type Contenus, lire, type Lecture, resume } from '../domaine/configuration';
import type { Configuration as Lue } from '../domaine/types';
import { c } from '../theme';
import { Icone, relief, s } from './base';
import { Ligne } from './configuration/commun';
import { Phases, Scenarios } from './configuration/Journee';
import { Equipements, Groupes, Pieces } from './configuration/Maison';
import { Appareils, Profils, Supervision, Tarif } from './configuration/Technique';

const NOMS: Record<string, string> = {
  'pieces.yaml': 'Pièces',
  'equipements.yaml': 'Équipements',
  'groupes.yaml': 'Groupes',
  'scenarios.yaml': 'Scénarios',
  'phases.yaml': 'Phases de la journée',
  'supervision.yaml': 'Supervision et sauvegarde',
  'mesures.yaml': 'Appareils du réseau',
  'profils.yaml': 'Profils',
  'energie.yaml': 'Tarif de l’électricité',
};

/** L'ordre de NOMS ; un fichier nouveau va à la fin. */
const rang = (nom: string) => {
  const i = Object.keys(NOMS).indexOf(nom);
  return i < 0 ? Object.keys(NOMS).length : i;
};

const DESSINS: { [N in keyof Contenus]: (donnees: Contenus[N], l: Lecture) => ReactNode } = {
  'pieces.yaml': (_, l) => <Pieces l={l} />,
  'equipements.yaml': (_, l) => <Equipements l={l} />,
  'groupes.yaml': (_, l) => <Groupes l={l} />,
  'scenarios.yaml': (d, l) => <Scenarios l={l} scenarios={d.scenarios} phases={(l.elements['phases.yaml']?.donnees as Contenus['phases.yaml'] | undefined)?.phases ?? []} />,
  'phases.yaml': (d) => <Phases phases={d.phases} />,
  'supervision.yaml': (d, l) => <Supervision l={l} donnees={d} />,
  'mesures.yaml': (d) => <Appareils mesures={d.mesures} />,
  'profils.yaml': (d) => <Profils profils={d.profils} />,
  'energie.yaml': (d) => <Tarif tarifs={d.tarifs} />,
};

/** L'élément dessiné, ou ce qui empêche de le faire ; le texte suit s'il est illisible. */
function Visuel({ l, nom, fichier, texte }: Readonly<{ l: Lecture; nom: string; fichier: () => void; texte: ReactNode }>) {
  const element = l.elements[nom];
  if (element.erreur) {
    return (
      <>
        <Ligne icone="alert-circle-outline" couleur={c.attention} texte={`Impossible de dessiner ce fichier : ${element.erreur}.`} />
        {texte}
      </>
    );
  }
  const dessiner = DESSINS[nom as keyof Contenus] as ((donnees: unknown, l: Lecture) => ReactNode) | undefined;
  return (
    <>
      {element.inconnus.length > 0 && (
        <Pressable accessibilityRole="button" onPress={fichier} style={[g.alerte, relief]}>
          <Ligne icone="alert-circle-outline" couleur={c.attention} texte="Un réglage n’est pas dessiné ici. Voir le fichier." />
        </Pressable>
      )}
      {dessiner?.(element.donnees, l)}
    </>
  );
}

export function Configuration({
  lue, large, origine, retour, accent,
}: Readonly<{ lue: Lue | undefined; large: boolean; origine: string; retour: () => void; accent: { fond: string; encre: string } }>) {
  const [choisi, setChoisi] = useState('pieces.yaml');
  const [brut, setBrut] = useState(false);
  const l = useMemo(() => lire(lue?.fichiers ?? []), [lue]);
  const fichiers = [...(lue?.fichiers ?? [])].sort((a, b) => rang(a.nom) - rang(b.nom));
  const fichier = fichiers.find((f) => f.nom === choisi);
  const liste = (
    <View style={{ gap: 10 }}>
      {fichiers.map((f) => {
        const ici = f.nom === choisi;
        const encre = ici ? accent.encre : c.encre;
        return (
          <Pressable
            key={f.nom}
            testID={`element-${f.nom}`}
            accessibilityRole="button"
            accessibilityState={{ selected: ici }}
            onPress={() => setChoisi(f.nom)}
            style={[g.fichier, relief, ici && { backgroundColor: accent.fond }]}
          >
            <View style={{ flex: 1 }}>
              <Text style={[s.texte, { fontWeight: '700', color: encre }]}>{NOMS[f.nom] ?? f.nom}</Text>
              <Text style={[s.doux, ici && { color: encre }]}>{resume(f.nom, l.elements[f.nom])}</Text>
            </View>
            <Icone name="chevron-right" size={22} color={encre} />
          </Pressable>
        );
      })}
    </View>
  );
  const texte = fichier && (
    <ScrollView horizontal style={g.cadre}>
      <Text testID="contenu" selectable style={g.texte}>{fichier.contenu}</Text>
    </ScrollView>
  );
  const element = fichier && (
    <View testID="element" style={{ gap: 14 }}>
      <View style={g.entete}>
        <View>
          <Text accessibilityRole="header" style={s.intertitre}>{NOMS[fichier.nom] ?? fichier.nom}</Text>
          <Text style={s.doux}>{fichier.nom}</Text>
        </View>
        <View style={g.formes}>
          {[false, true].map((v) => {
            const ici = brut === v;
            return (
              <Pressable
                key={String(v)}
                accessibilityRole="button"
                accessibilityState={{ selected: ici }}
                onPress={() => setBrut(v)}
                style={[g.forme, ici && { backgroundColor: accent.fond }]}
              >
                <Text style={[s.texte, { fontWeight: '700', color: ici ? accent.encre : c.encre }]}>{v ? 'Fichier' : 'Visuel'}</Text>
              </Pressable>
            );
          })}
        </View>
      </View>
      {brut ? texte : <Visuel l={l} nom={fichier.nom} fichier={() => setBrut(true)} texte={texte} />}
    </View>
  );
  return (
    <ScrollView contentContainerStyle={s.ecran}>
      <Pressable accessibilityRole="button" onPress={retour} style={g.retour}>
        <Icone name="chevron-left" size={24} color={accent.fond} />
        <Text style={[s.texte, { color: accent.fond, fontWeight: '700' }]}>{origine}</Text>
      </Pressable>
      <Text accessibilityRole="header" style={s.titre}>Configuration du hub</Text>
      <Text style={s.doux}>{lue ? `Lecture seule. Empreinte ${lue.empreinte.slice(0, 8)}.` : 'Pas encore lu'}</Text>
      {large ? (
        <View style={g.colonnes}>
          <View style={g.liste}>{liste}</View>
          <View style={{ flex: 1, minWidth: 0 }}>{element}</View>
        </View>
      ) : (
        <>
          {liste}
          {element}
        </>
      )}
    </ScrollView>
  );
}

const g = StyleSheet.create({
  retour: { flexDirection: 'row', alignItems: 'center', gap: 4, minHeight: 48 },
  colonnes: { flexDirection: 'row', gap: 16, alignItems: 'flex-start' },
  liste: { width: 248 },
  entete: { flexDirection: 'row', flexWrap: 'wrap', gap: 12, justifyContent: 'space-between', alignItems: 'center' },
  formes: { flexDirection: 'row', gap: 4, backgroundColor: c.bandeau, borderRadius: 14, padding: 4 },
  forme: { minHeight: 44, justifyContent: 'center', paddingHorizontal: 18, borderRadius: 12 },
  alerte: { backgroundColor: c.surface, borderRadius: 14, padding: 12 },
  fichier: { flexDirection: 'row', alignItems: 'center', gap: 8, backgroundColor: c.surface, borderRadius: 14, paddingHorizontal: 14, paddingVertical: 10 },
  cadre: { backgroundColor: c.bandeau, borderRadius: 16, padding: 16 },
  texte: { color: c.encre, fontSize: 13, lineHeight: 21, fontFamily: Platform.OS === 'web' ? 'monospace' : undefined },
});
