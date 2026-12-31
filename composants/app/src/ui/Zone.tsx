// La zone d'un graphe : le curseur, au doigt, à la souris ou au clavier, et son
// infobulle (E06 AD-97). Version web seulement.
import { useState, type ReactNode } from 'react';
import { StyleSheet, Text, View } from 'react-native';
import { c } from '../theme';
import { s } from './base';

export interface Bulle {
  /** Où elle se pose, de 0 à 1 sur la largeur tracée. */
  part: number;
  titre: string;
  lignes?: { nom?: string; valeur: string; couleur?: string }[];
}

export function Zone({
  hauteur, gauche = 0, droite = 0, label, viser, fleche, bulle, children,
}: Readonly<{
  hauteur: number;
  /** Les marges de la zone tracée. */
  gauche?: number;
  droite?: number;
  label: string;
  /** La part visée de la zone tracée, ou null hors d'elle. */
  viser: (part: number | null) => void;
  /** Les flèches du clavier : un point à la fois. */
  fleche?: (sens: -1 | 1) => void;
  bulle?: Bulle;
  children: (largeur: number) => ReactNode;
}>) {
  const [largeur, setLargeur] = useState(0);
  const large = Math.max(0, largeur - gauche - droite);
  const pointe = (e: { currentTarget: unknown; nativeEvent: unknown }) => {
    const boite = (e.currentTarget as Element).getBoundingClientRect();
    const part = ((e.nativeEvent as PointerEvent).clientX - boite.left - gauche) / large;
    viser(part < 0 || part > 1 ? null : part);
  };
  // Le doigt levé laisse la valeur à l'écran ; la souris partie l'enlève.
  const sort = (e: { nativeEvent: unknown }) => {
    if ((e.nativeEvent as PointerEvent).pointerType === 'mouse') viser(null);
  };
  const touches = {
    tabIndex: 0,
    onPointerDown: pointe,
    onPointerMove: pointe,
    onPointerLeave: sort,
    onKeyDown: (e: { key: string; preventDefault: () => void }) => {
      if (!fleche || (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight')) return;
      e.preventDefault();
      fleche(e.key === 'ArrowLeft' ? -1 : 1);
    },
  } as object;
  const x = bulle ? gauche + bulle.part * large : 0;
  // Du côté où il y a de la place.
  const place = bulle && bulle.part > 0.5 ? { right: largeur - x + 10 } : { left: x + 10 };

  return (
    <View
      {...touches}
      accessible
      accessibilityRole="image"
      accessibilityLabel={label}
      style={[st.zone, { height: hauteur }, bulle && st.devant]}
      onLayout={(e) => setLargeur(e.nativeEvent.layout.width)}
    >
      {large > 0 && children(largeur)}
      {bulle && large > 0 && (
        <View testID="infobulle" pointerEvents="none" style={[st.bulle, place, !bulle.lignes && st.plate]}>
          <Text style={s.doux}>{bulle.titre}</Text>
          {bulle.lignes?.map((l) => (
            <View key={l.nom ?? l.valeur} style={st.ligne}>
              {l.couleur && <View style={[st.point, { backgroundColor: l.couleur }]} />}
              {l.nom && <Text style={[s.texte, st.nom]}>{l.nom}</Text>}
              <Text style={[s.texte, st.valeur]}>{l.valeur}</Text>
            </View>
          ))}
        </View>
      )}
    </View>
  );
}

const st = StyleSheet.create({
  zone: { touchAction: 'pan-y' } as object,
  devant: { zIndex: 10 },
  bulle: { position: 'absolute', top: 4, backgroundColor: c.fond, borderColor: c.trait, borderWidth: 1, borderRadius: 10, paddingHorizontal: 10, paddingVertical: 6 },
  // Une bande est basse : une seule ligne.
  plate: { top: -5, paddingVertical: 3 },
  ligne: { flexDirection: 'row', alignItems: 'center', gap: 6 },
  point: { width: 10, height: 10, borderRadius: 5 },
  nom: { flexGrow: 1, marginRight: 8 },
  valeur: { fontWeight: '700' },
});
