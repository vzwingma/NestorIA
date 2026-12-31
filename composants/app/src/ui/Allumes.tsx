// Lumières, volets et ouvertures d'une pièce ou de toute la maison (E06 AD-88,
// AD-89).
import { Pressable, StyleSheet, Text, View } from 'react-native';
import { aBandes, barres, genreDe, joursDeSemaine, jusqua, paquets, resumeDeBande, seriesDe, type Genre } from '../domaine/bandes';
import { intervalles, type Historique, type Periode, type Point } from '../domaine/historique';
import type { Equipement, Piece } from '../domaine/types';
import { c } from '../theme';
import { AxeDuJour, Bande, Barres } from './Bandes';
import { Bouton, s } from './base';
import { Carte } from './Carte';

/** Ce qui est lu de plusieurs requêtes. */
export interface Lues {
  /** Une réponse, pour les bornes de la période. */
  h?: Historique;
  series: Map<string, Historique['series'][number]>;
  /** La réponse de chaque série : son découpage du temps est le sien. */
  reponses: Map<string, Historique>;
  /** Séries dont la requête a échoué. */
  ratees: ReadonlySet<string>;
  /** Une requête a échoué : hub trop ancien, ou base qui ne répond pas. */
  panne?: { ancien: boolean; relire: () => void };
}

/** La hauteur d'une bande en plein écran. */
const GRANDE = 34;

export type Lire = (paquets: string[][], periode: Periode) => Lues;

function couleurDe(genre: Genre, accent: string) {
  if (genre === 'lumiere') return accent;
  return genre === 'volet' ? c.volet : c.encre;
}

/** Les points d'une série, ou rien tant qu'elle n'est pas lue. */
function points(l: Lues, nom: string | undefined): Point[] | undefined {
  const serie = nom ? l.series.get(nom) : undefined;
  const h = nom ? l.reponses.get(nom) : undefined;
  return serie && h ? jusqua(intervalles(h, serie), Date.now()) : undefined;
}

/** La phrase d'une lecture ratée, comme pour les courbes (E06-REQ-108). */
function Panne({ lues }: Readonly<{ lues: Lues }>) {
  if (!lues.panne) return null;
  const { ancien, relire } = lues.panne;
  return (
    <View testID="bandes-panne" style={st.entete}>
      <Text style={s.texte}>{ancien ? "Mettez à jour le hub pour voir l'historique." : "L'historique ne répond pas."}</Text>
      {!ancien && <Bouton titre="Réessayer" onPress={relire} />}
    </View>
  );
}

const attente = (l: Lues, nom: string) => (l.ratees.has(nom) ? 'Pas lu' : 'Lecture…');

/** Un jour : une bande par équipement. */
function ligneDuJour(e: Equipement, l: Lues, accent: string, hauteur?: number) {
  const genre = genreDe(e)!;
  const noms = seriesDe(e, 'jour');
  const etat = points(l, noms.etat);
  return (
    <Bande
      key={e.id}
      hauteur={hauteur}
      ligne={{
        cle: e.id, nom: e.nom, genre, couleur: couleurDe(genre, accent),
        de: Date.parse(l.h?.de ?? '') || 0, a: Date.parse(l.h?.a ?? '') || 1,
        etat, hauteur: points(l, noms.hauteur),
        texte: etat ? resumeDeBande(genre, etat, l.series.get(noms.etat)?.nombre) : attente(l, noms.etat),
      }}
    />
  );
}

/** Une semaine : une carte par équipement, une ligne par jour. */
function Semaine({ equipement: e, lues: l, accent }: Readonly<{ equipement: Equipement; lues: Lues; accent: string }>) {
  const genre = genreDe(e)!;
  const noms = seriesDe(e, 'semaine');
  const etat = points(l, noms.etat);
  const hauteur = points(l, noms.hauteur);
  if (!etat || !l.h) {
    return (
      <View testID={`carte-${e.nom}`} style={st.carte}>
        <Text style={s.intertitre}>{e.nom}</Text>
        <Text style={s.doux}>{attente(l, noms.etat)}</Text>
      </View>
    );
  }
  const serie = l.series.get(noms.etat)!;
  const jours = joursDeSemaine(Date.parse(l.h.de));
  return (
    <Carte testID={`carte-${e.nom}`} titre={e.nom} style={st.carte}>
      {(plein) => (
        <>
          {jours.map((j) => {
            const dans = (p: Point) => p.de >= j.de && p.de < j.a;
            const duJour = etat.filter(dans);
            const nombre = serie.nombre?.filter((_, i) => dans(etat[i]));
            const nom = new Date(j.de).toLocaleDateString('fr-FR', { timeZone: 'Europe/Paris', weekday: 'short', day: 'numeric' });
            return (
              <Bande
                key={j.de}
                hauteur={plein ? GRANDE : undefined}
                ligne={{
                  cle: `${e.id}-${j.de}`, nom, genre, couleur: couleurDe(genre, accent), de: j.de, a: j.a,
                  etat: duJour, hauteur: hauteur?.filter(dans),
                  texte: duJour.length ? resumeDeBande(genre, duJour, nombre) : '',
                }}
              />
            );
          })}
          <AxeDuJour de={jours[0].de} />
        </>
      )}
    </Carte>
  );
}

/** Un mois ou une année : des heures par jour. */
function Heures({ equipement: e, lues: l, periode, accent }: Readonly<{ equipement: Equipement; lues: Lues; periode: Periode; accent: string }>) {
  const genre = genreDe(e)!;
  const nom = seriesDe(e, periode).etat;
  const serie = l.series.get(nom);
  const h = l.reponses.get(nom);
  const lignes = serie && h ? barres(h, serie) : null;
  const titre = periode === 'mois' ? 'heures par jour' : 'heures par jour, en moyenne';
  const sous = <Text style={s.doux}>{genre === 'lumiere' ? `Allumée, ${titre}` : `Ouvert, ${titre}`}</Text>;
  return (
    <Carte testID={`carte-${e.nom}`} titre={e.nom} note={sous} style={st.carte}>
      {(plein) => (lignes?.some((b) => b.heures !== null)
        ? <Barres barres={lignes} periode={periode} couleur={couleurDe(genre, accent)} titre={e.nom} plein={plein} />
        : <Text style={s.doux}>{serie ? 'Pas de donnée' : attente(l, nom)}</Text>)}
    </Carte>
  );
}

/** Les bandes d'une pièce, sous ses courbes. */
export function AllumesDeLaPiece({
  equipements, periode, useLire, accent,
}: Readonly<{ equipements: Equipement[]; periode: Periode; useLire: Lire; accent: string }>) {
  const lues = useLire(paquets(equipements.map((e) => seriesDe(e, periode)), periode === 'semaine' ? 4 : 8), periode);
  if (periode === 'jour') {
    return (
      <Carte testID="allumes" titre="Lumières, volets, ouvertures" style={[st.carte, st.large]}>
        {(plein) => (
          <>
            <Panne lues={lues} />
            {equipements.map((e) => ligneDuJour(e, lues, accent, plein ? GRANDE : undefined))}
            {lues.h && <AxeDuJour de={Date.parse(lues.h.de)} />}
          </>
        )}
      </Carte>
    );
  }
  return (
    <View testID="allumes" style={st.grille}>
      <Panne lues={lues} />
      {equipements.map((e) =>
        periode === 'semaine'
          ? <Semaine key={e.id} equipement={e} lues={lues} accent={accent} />
          : <Heures key={e.id} equipement={e} lues={lues} periode={periode} accent={accent} />)}
    </View>
  );
}

/** Toute la maison, sur un jour : pièce par pièce, dans l'ordre du hub. */
export function ToutelaMaison({
  pieces, equipements, useLire, accent, ouvrir,
}: Readonly<{ pieces: Piece[]; equipements: Equipement[]; useLire: Lire; accent: string; ouvrir: (id: string) => void }>) {
  const parPiece = pieces.map((p) => ({ piece: p, siens: aBandes(equipements, p.id) })).filter((x) => x.siens.length);
  const lues = useLire(paquets(parPiece.flatMap((x) => x.siens).map((e) => seriesDe(e, 'jour')), 8), 'jour');
  return (
    <Carte testID="maison-entiere" titre="Toute la maison" style={[st.carte, st.large]}>
      {(plein) => (
        <>
          <Panne lues={lues} />
          {parPiece.map(({ piece, siens }) => (
            <View key={piece.id} testID={`maison-${piece.nom}`} style={st.piece}>
              <Pressable accessibilityRole="button" accessibilityLabel={`Ouvrir ${piece.nom}`} onPress={() => ouvrir(piece.id)}>
                <Text style={s.intertitre}>{`${piece.nom} ›`}</Text>
              </Pressable>
              {siens.map((e) => ligneDuJour(e, lues, accent, plein ? GRANDE : undefined))}
            </View>
          ))}
          {lues.h && <AxeDuJour de={Date.parse(lues.h.de)} />}
        </>
      )}
    </Carte>
  );
}

const st = StyleSheet.create({
  carte: { flexGrow: 1, flexBasis: 420, backgroundColor: c.surface, borderRadius: 16, padding: 14, gap: 6 },
  large: { flexBasis: '100%' },
  grille: { flexBasis: '100%', flexDirection: 'row', flexWrap: 'wrap', gap: 14 },
  entete: { flexDirection: 'row', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' },
  piece: { gap: 6, marginBottom: 8 },
});
