// Plan de l'appartement, d'après la place des pièces donnée par le hub (E06 AD-11).
import type { ReactNode } from 'react';
import { Pressable, StyleSheet, Text, View } from 'react-native';
import { aBandes } from '../domaine/bandes';
import { resumePiece, statut, type Fait } from '../domaine/affichage';
import { lire, releve } from '../domaine/chauffage';
import type { Equipement, Maison, Piece } from '../domaine/types';
import { sensDe } from '../domaine/volet';
import { c } from '../theme';
import { Icone } from './base';
import { useFenetre } from './fenetre';
import { IconeVolet } from './IconeVolet';
import { Douteuse, Mesure } from './Mesure';

function Ligne({ fait, encre, volets }: Readonly<{ fait: Fait; encre: string; volets: Equipement[] }>) {
  if (fait.genre === 'temperature') {
    return (
      <Douteuse si={!!fait.douteuse} couleur={encre === c.encre ? undefined : encre}>
        <Text style={[s.temperature, { color: encre }]}>{fait.court}</Text>
      </Douteuse>
    );
  }
  return (
    <View style={s.fait}>
      {/* Un volet, une icône : la même que sur sa tuile. */}
      {fait.genre === 'volets' ? (
        volets.map((v) => (
          <IconeVolet key={v.id} petit couleur={encre} position={v.etat.position} sens={v.mouvement && sensDe(v.mouvement.cible, v.etat.position)} />
        ))
      ) : (
        <Icone name="lightbulb-on-outline" size={13} color={encre} />
      )}
      <Text numberOfLines={1} style={[s.detail, { color: encre }]}>{fait.court}</Text>
    </View>
  );
}

/** Les pièces à leur place, dans le contour de l'appartement ; celles sans place, dessous. */
export function Disposition({
  pieces, rendre, contour, pointille = false, hauteur, repere = 'plan',
}: Readonly<{
  pieces: Piece[];
  rendre: (p: Piece, place: object) => ReactNode;
  contour: string;
  pointille?: boolean;
  /** Sur écran large ; sinon la hauteur suit la largeur de la fenêtre. */
  hauteur?: number;
  /** Pour les tests : deux onglets restent montés. */
  repere?: string;
}>) {
  const largeur = useFenetre().width;
  const places = pieces.filter((p) => p.plan);
  return (
    <View style={s.tout}>
      {places.length > 0 && (
        <View
          testID={repere}
          style={[s.contour, { borderColor: contour, borderStyle: pointille ? 'dashed' : 'solid', height: hauteur ?? Math.min(largeur, 520) * 0.72 }]}
        >
          <View style={s.interieur}>
            {places.map((p) =>
              rendre(p, {
                position: 'absolute',
                left: `${p.plan!.x}%`,
                top: `${p.plan!.y}%`,
                width: `${p.plan!.largeur}%`,
                height: `${p.plan!.hauteur}%`,
              }),
            )}
          </View>
        </View>
      )}
      {pieces.filter((p) => !p.plan).map((p) => rendre(p, { minHeight: 64 }))}
    </View>
  );
}

export function Plan({
  maison, choisie, choisir, accent, injoignable, hauteur, mesures = false, historique,
}: Readonly<{
  maison: Maison;
  choisie?: string;
  choisir?: (id: string) => void;
  accent?: { fond: string; encre: string };
  /** Onglet « Températures » : les mesures seules, sans appui (E06 AD-51). */
  mesures?: boolean;
  /** Écran large : un appui sur une pièce mesurée ouvre son historique (E06 AD-81). */
  historique?: (id: string) => void;
  injoignable: boolean;
  hauteur?: number;
}>) {
  const presence = statut(maison.statuts, 'presence')?.valeur;
  const absents = !injoignable && presence === 'absents';
  let contour = c.absents;
  if (!injoignable && presence === 'presents') contour = c.presents;
  const aUnHistorique = (p: Piece) => !!p.mesure || aBandes(maison.equipements, p.id).length > 0;
  const mesure = (p: Piece, place: object) => {
    const r = releve(p, maison);
    const nom = [p.nom, r && lire(r)].filter(Boolean).join(', ');
    const contenu = (
      <View style={[s.piece, { backgroundColor: c.surface }]}>
        <Text numberOfLines={2} style={[s.nom, { color: c.encre }]}>{p.nom}</Text>
        {r && <Mesure releve={r} grande />}
        {historique && aUnHistorique(p) && <View style={s.courbe}><Icone name="chart-line" size={16} color={c.encreDouce} /></View>}
      </View>
    );
    if (historique && aUnHistorique(p)) {
      return (
        <Pressable key={p.id} accessibilityRole="button" accessibilityLabel={`${nom}, voir l'historique`} onPress={() => historique(p.id)} style={[s.case, place]}>
          {contenu}
        </Pressable>
      );
    }
    return <View key={p.id} accessible accessibilityLabel={nom} style={[s.case, place]}>{contenu}</View>;
  };
  const piece = (p: Piece, place: object) => {
    if (mesures) return mesure(p, place);
    const lignes = resumePiece(p, maison);
    const allumee = lignes.some((l) => l.genre === 'lumieres');
    const encre = allumee ? accent!.encre : c.encre;
    const volets = maison.equipements.filter((e) => e.pieceId === p.id && e.type === 'volet');
    const ici = p.id === choisie;
    return (
      <Pressable
        key={p.id}
        accessibilityRole="button"
        accessibilityState={{ selected: ici }}
        accessibilityLabel={[p.nom, ...lignes.map((l) => l.texte), ici ? 'choisie' : ''].filter(Boolean).join(', ')}
        onPress={() => choisir?.(p.id)}
        style={[s.case, place]}
      >
        <View style={[s.piece, { backgroundColor: allumee ? accent!.fond : c.surface }, ici && s.choisie]}>
          <Text numberOfLines={2} style={[s.nom, { color: encre }]}>{p.nom}</Text>
          {lignes.map((l) => (
            <Ligne key={l.genre} fait={l} encre={encre} volets={volets} />
          ))}
        </View>
      </Pressable>
    );
  };

  // La présence se lit sur le contour, et en texte dans le bandeau.
  return <Disposition repere={mesures ? 'plan-mesures' : 'plan'} pieces={maison.pieces} rendre={piece} contour={contour} pointille={absents} hauteur={hauteur} />;
}

const s = StyleSheet.create({
  tout: { gap: 8 },
  contour: { borderWidth: 2, borderRadius: 12, padding: 2 },
  interieur: { flex: 1 },
  case: { padding: 2 },
  piece: { flex: 1, borderRadius: 4, padding: 6, gap: 1, borderWidth: 2, borderColor: 'transparent', overflow: 'hidden' },
  choisie: { borderColor: c.blanc },
  // Deux lignes réservées : les températures restent alignées d'une pièce à l'autre.
  nom: { fontSize: 14, lineHeight: 18, minHeight: 36, fontWeight: '700' },
  courbe: { position: 'absolute', right: 6, bottom: 6 },
  temperature: { fontSize: 21, fontWeight: '300', marginBottom: 2 },
  fait: { flexDirection: 'row', alignItems: 'center', gap: 3 },
  detail: { fontSize: 12, flexShrink: 1 },
});
