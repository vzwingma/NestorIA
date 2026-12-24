// Plan de l'appartement, d'après la place des pièces donnée par le hub (E06 AD-11).
import { Pressable, StyleSheet, Text, useWindowDimensions, View } from 'react-native';
import { resumePiece, statut, type Fait } from '../domaine/affichage';
import type { Maison, Piece } from '../domaine/types';
import { c } from '../theme';
import { Icone } from './base';

const ICONES = { lumieres: 'lightbulb-on-outline', volets: 'window-shutter' } as const;

function Ligne({ fait, encre }: Readonly<{ fait: Fait; encre: string }>) {
  if (fait.genre === 'temperature') return <Text style={[s.temperature, { color: encre }]}>{fait.court}</Text>;
  return (
    <View style={s.fait}>
      <Icone name={ICONES[fait.genre]} size={13} color={encre} />
      <Text numberOfLines={1} style={[s.detail, { color: encre }]}>{fait.court}</Text>
    </View>
  );
}

export function Plan({
  maison, choisie, choisir, accent, injoignable, hauteur,
}: Readonly<{
  maison: Maison;
  choisie: string;
  choisir: (id: string) => void;
  accent: { fond: string; encre: string };
  injoignable: boolean;
  /** Sur écran large ; sinon la hauteur suit la largeur de la fenêtre. */
  hauteur?: number;
}>) {
  const largeur = useWindowDimensions().width;
  const presence = statut(maison.statuts, 'presence')?.valeur;
  const absents = !injoignable && presence === 'absents';
  const places = maison.pieces.filter((p) => p.plan);
  const autres = maison.pieces.filter((p) => !p.plan);
  let contour = c.absents;
  if (!injoignable && presence === 'presents') contour = c.presents;
  let mention = '';
  if (absents) mention = 'Absents';
  else if (!injoignable && presence !== 'presents') mention = 'Présence inconnue';

  const piece = (p: Piece, place?: object) => {
    const lignes = resumePiece(p, maison.equipements);
    const allumee = lignes.some((l) => l.genre === 'lumieres');
    const encre = allumee ? accent.encre : c.encre;
    const volets = maison.equipements.filter((e) => e.pieceId === p.id && e.type === 'volet');
    const ici = p.id === choisie;
    return (
      <Pressable
        key={p.id}
        accessibilityRole="button"
        accessibilityState={{ selected: ici }}
        accessibilityLabel={[p.nom, ...lignes.map((l) => l.texte), ici ? 'choisie' : ''].filter(Boolean).join(', ')}
        onPress={() => choisir(p.id)}
        style={[s.case, place]}
      >
        <View style={[s.piece, { backgroundColor: allumee ? accent.fond : c.surface }, ici && s.choisie]}>
          {volets.length > 0 && (
            <View style={s.barres}>
              {volets.map((v) => (
                <View key={v.id} style={s.barre}>
                  <View style={{ width: `${v.etat.position ?? 0}%`, backgroundColor: c.barreOuverte }} />
                </View>
              ))}
            </View>
          )}
          <Text numberOfLines={2} style={[s.nom, { color: encre }]}>{p.nom}</Text>
          {lignes.map((l) => (
            <Ligne key={l.genre} fait={l} encre={encre} />
          ))}
        </View>
      </Pressable>
    );
  };

  return (
    <View style={s.tout}>
      {/* Présents : dit par le contour, et en texte pour TalkBack. */}
      {mention ? <Text style={s.mention}>{mention}</Text> : !injoignable && <Text style={s.lu}>Présents</Text>}
      {places.length > 0 && (
        <View
          testID="plan"
          style={[s.contour, { borderColor: contour, borderStyle: absents ? 'dashed' : 'solid', height: hauteur ?? Math.min(largeur, 520) * 0.72 }]}
        >
          <View style={s.interieur}>
            {places.map((p) =>
              piece(p, {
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
      {autres.map((p) => piece(p, { minHeight: 64 }))}
    </View>
  );
}

const s = StyleSheet.create({
  tout: { gap: 8 },
  contour: { borderWidth: 2, borderRadius: 12, padding: 2 },
  interieur: { flex: 1 },
  case: { padding: 2 },
  piece: { flex: 1, borderRadius: 4, padding: 6, gap: 1, borderWidth: 2, borderColor: 'transparent', overflow: 'hidden' },
  choisie: { borderColor: c.blanc },
  barres: { flexDirection: 'row', gap: 4, marginBottom: 2 },
  barre: { flex: 1, height: 5, backgroundColor: c.barreFermee, flexDirection: 'row', borderWidth: 1, borderColor: c.fond },
  // Deux lignes réservées : les températures restent alignées d'une pièce à l'autre.
  nom: { fontSize: 14, lineHeight: 18, minHeight: 36, fontWeight: '700' },
  temperature: { fontSize: 21, fontWeight: '300', marginBottom: 2 },
  fait: { flexDirection: 'row', alignItems: 'center', gap: 3 },
  detail: { fontSize: 12, flexShrink: 1 },
  mention: { color: c.encreDouce, fontSize: 14 },
  lu: { position: 'absolute', width: 1, height: 1, overflow: 'hidden', opacity: 0 },
});
