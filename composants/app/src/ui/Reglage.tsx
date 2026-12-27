// Réglage d'une lumière ou d'un volet (appui long).
import { Text, View } from 'react-native';
import { AmpouleARegler } from './AmpouleARegler';
import { Bouton, Feuille, s } from './base';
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
