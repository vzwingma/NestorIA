// Vue « Zigbee » : le plan, les équipements à leur place et leurs liens
// (E06 AD-25). La carte dit « liens relevés » : le hub ne connaît pas le trajet
// des messages.
import { useState } from 'react';
import { Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import { jourEtHeure } from '../domaine/affichage';
import type { Constat, EtatMaison, Niveau } from '../domaine/etat';
import type { CarteZigbee, Equipement, Piece } from '../domaine/types';
import { controle, COORDINATEUR, inconnus, liens, liensTraces, meilleurLien, nomCourt, places, titreCarte, type Point } from '../domaine/zigbee';
import { c } from '../theme';
import { Bouton, Icone, s, type NomIcone } from './base';
import { APPARENCE, Ligne, st } from './Etat';

const RAYON = 22;

export function Zigbee({
  carte, pieces, equipements, etat, large, hauteur, titre, relever, attente, refus, icones,
}: Readonly<{
  carte: CarteZigbee | undefined;
  pieces: Piece[];
  equipements: Equipement[];
  etat: EtatMaison;
  large: boolean;
  hauteur: number;
  titre: React.ReactNode;
  relever: () => void;
  attente: boolean;
  refus: string;
  icones: Record<Equipement['type'], NomIcone>;
}>) {
  const [piece, setPiece] = useState('');
  const [choisi, setChoisi] = useState('');
  const [largeur, setLargeur] = useState(0);

  if (!carte) {
    return (
      <View style={s.ecran}>
        {titre}
        <Text style={s.doux}>Pas encore lu</Text>
      </View>
    );
  }

  const tous = liens(carte);
  const traces = liensTraces(tous, choisi);
  const sante = new Map(carte.pieces.flatMap((p) => p.equipements).map((e) => [e.equipementId, e]));
  const positions = places(carte, pieces);
  const pixel = (p: Point): Point => ({ x: (p.x * largeur) / 100, y: (p.y * hauteur) / 100 });
  const points = new Map([...positions].map(([id, p]) => [id, pixel(p)]));
  const fiche = (id: string) => equipements.find((e) => e.id === id);
  const nom = (id: string) => (id === COORDINATEUR ? 'ConBee' : nomCourt(fiche(id)));
  const niveau = (id: string): Niveau => etat.equipements.get(id)?.niveau ?? 'gris';

  const noeud = ([id, p]: [string, Point]) => {
    const coordinateur = id === COORDINATEUR;
    const a = APPARENCE[niveau(id)];
    // Le meilleur lien d'un équipement est celui du hub (AD-22), qui compte aussi
    // les liens vers un nœud inconnu.
    const relie = (coordinateur ? meilleurLien(tous, id) : sante.get(id)?.meilleurLien) !== undefined;
    const ici = id === choisi;
    let marque = a.marque;
    if (niveau(id) === 'ok') marque = c.presents;
    let icone: NomIcone = icones[fiche(id)?.type ?? 'bouton'];
    if (coordinateur) icone = 'pulse';
    else if (sante.get(id)?.coupeAuMur) icone = 'power-plug-off-outline';
    let fond = niveau(id) === 'panne' ? c.panne : c.fond;
    let bord = marque;
    let teinte = niveau(id) === 'ok' ? c.encre : marque;
    if (coordinateur) {
      fond = c.attention;
      bord = c.presents;
      teinte = c.fond;
    }
    if (ici) bord = c.blanc;
    return (
      <Pressable
        key={id}
        accessibilityRole="button"
        accessibilityState={{ selected: ici }}
        accessibilityLabel={[nom(id), etat.equipements.get(id)?.texte, !coordinateur && !relie && 'aucun lien relevé'].filter(Boolean).join(', ')}
        onPress={() => {
          setChoisi(ici ? '' : id);
          const sienne = coordinateur ? carte.coordinateur?.pieceId : fiche(id)?.pieceId;
          if (!ici && sienne) setPiece(sienne);
        }}
        style={[z.noeud, { left: p.x - 45, top: p.y - RAYON }]}
      >
        <View style={[z.rond, { backgroundColor: fond, borderColor: bord, borderStyle: relie || coordinateur ? 'solid' : 'dashed' }]}>
          <Icone name={icone} size={21} color={teinte} />
        </View>
        <Text numberOfLines={2} style={z.etiquette}>{nom(id)}</Text>
      </Pressable>
    );
  };

  const traits = traces.flatMap((l) => {
    const a = points.get(l.a);
    const b = points.get(l.b);
    if (!a || !b) return [];
    const autres = [...points].filter(([id]) => id !== l.a && id !== l.b).map(([, p]) => p);
    const q = controle(a, b, autres, RAYON + 6);
    const milieu = q ? { x: (a.x + 2 * q.x + b.x) / 4, y: (a.y + 2 * q.y + b.y) / 4 } : { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 };
    const faible = [l.a, l.b].some((id) => sante.get(id)?.anomalies.includes('lien_faible'));
    const d = q ? `M ${a.x} ${a.y} Q ${q.x} ${q.y} ${b.x} ${b.y}` : `M ${a.x} ${a.y} L ${b.x} ${b.y}`;
    return [{ cle: `${l.a}-${l.b}`, d, milieu, faible, lqi: l.lqi }];
  });

  const plan = (
    <View testID="carte-zigbee" style={{ height: hauteur }} onLayout={(e) => setLargeur(e.nativeEvent.layout.width)}>
      {pieces.filter((p) => p.plan).map((p) => (
        <Pressable
          key={p.id}
          accessibilityRole="button"
          accessibilityState={{ selected: p.id === piece }}
          accessibilityLabel={p.id === piece ? `${p.nom}, choisie` : p.nom}
          onPress={() => {
            setChoisi('');
            setPiece(p.id === piece ? '' : p.id);
          }}
          style={[z.case, { left: `${p.plan!.x}%`, top: `${p.plan!.y}%`, width: `${p.plan!.largeur}%`, height: `${p.plan!.hauteur}%` }]}
        >
          <View style={[z.piece, p.id === piece && { borderColor: c.blanc }]}>
            <Text numberOfLines={1} style={[s.texte, { fontWeight: '700' }]}>{p.nom}</Text>
          </View>
        </Pressable>
      ))}
      {largeur > 0 && (
        <>
          <Svg width={largeur} height={hauteur} style={z.calque}>
            {traits.map((t) => (
              <Path key={t.cle} testID="lien" d={t.d} fill="none" stroke={t.faible ? c.attention : c.presents} strokeWidth={1.5 + (t.lqi / 255) * 3} />
            ))}
          </Svg>
          {[...points].map(noeud)}
          {traits.map((t) => (
            <Text key={t.cle} style={[z.qualite, { left: t.milieu.x - 17, top: t.milieu.y - 10 }]}>{t.lqi}</Text>
          ))}
        </>
      )}
    </View>
  );

  const ligne = (e: Equipement) => {
    const v = sante.get(e.id);
    if (!v) return null;
    const lqi = v.meilleurLien;
    const principal = etat.equipements.get(e.id);
    const faits = [
      principal && principal.niveau !== 'ok' && principal.texte,
      v.pile !== undefined && `pile à ${v.pile} %`,
      lqi === undefined ? 'aucun lien relevé' : `lien ${lqi} sur 255`,
    ].filter(Boolean).join(', ');
    const constat: Constat = { id: e.id, nom: e.nom, niveau: principal?.niveau ?? 'gris', texte: faits.charAt(0).toUpperCase() + faits.slice(1) };
    const autres = choisi === e.id
      ? tous.filter((l) => l.a === e.id || l.b === e.id).map((l) => `Vers ${nom(l.a === e.id ? l.b : l.a)} : ${l.lqi} sur 255`)
      : [];
    const emission = v.derniereEmission ? [`Dernière émission le ${jourEtHeure(v.derniereEmission)}`] : [];
    return (
      <Pressable key={e.id} accessibilityRole="button" onPress={() => setChoisi(choisi === e.id ? '' : e.id)}>
        <Ligne constat={constat} icone={icones[e.type]} plus={[...emission, ...autres]} />
      </Pressable>
    );
  };

  // Une pièce sans position est listée sous le plan, avec les mêmes règles.
  const sansPlace = pieces
    .filter((p) => !p.plan && carte.pieces.some((x) => x.pieceId === p.id && x.equipements.length))
    .map((p) => <Bouton key={p.id} titre={p.nom} onPress={() => setPiece(p.id === piece ? '' : p.id)} />);
  const ici = pieces.find((p) => p.id === piece);
  const absents = inconnus(carte);
  const panneau = (
    <>
      {ici ? (
        <View testID="piece-zigbee" style={st.cadre}>
          <Text style={[s.section, { paddingHorizontal: 8 }]}>{ici.nom}</Text>
          {equipements.filter((e) => e.pieceId === ici.id).map(ligne)}
        </View>
      ) : (
        <Text style={s.doux}>Touchez une pièce ou un équipement.</Text>
      )}
      <Text testID="releve" style={s.doux}>
        {carte.maillage ? `Relevé des liens : ${jourEtHeure(carte.maillage.releveLe)}` : "Les liens ne sont pas encore relevés."}
      </Text>
      <Bouton titre={attente ? 'Relevé en cours…' : 'Refaire le relevé'} desactive={attente} onPress={relever} />
      {!!refus && <Text accessibilityLiveRegion="polite" style={[s.texte, { color: c.attention }]}>{refus}</Text>}
    </>
  );
  const legende = (
    <>
      <Text style={s.doux}>Un trait par équipement : son meilleur lien. Plus il est épais, meilleur il est. Contour pointillé : aucun lien relevé.</Text>
      {absents.length > 0 && <Text style={s.doux}>{`Nœuds inconnus du hub : ${absents.join(', ')}`}</Text>}
    </>
  );
  const entete = <Text testID="bilan-zigbee" accessibilityRole="header" style={s.titre}>{titreCarte(carte)}</Text>;

  if (!large) {
    return (
      <ScrollView contentContainerStyle={s.ecran}>
        {titre}
        {entete}
        {plan}
        {sansPlace}
        {legende}
        {panneau}
      </ScrollView>
    );
  }
  return (
    <View style={[s.ecran, { flex: 1 }]}>
      {titre}
      {entete}
      <View style={z.colonnes}>
        <ScrollView style={{ flex: 2 }} contentContainerStyle={{ gap: 14 }}>{plan}{sansPlace}{legende}</ScrollView>
        <ScrollView style={{ flex: 1 }} contentContainerStyle={{ gap: 14 }}>{panneau}</ScrollView>
      </View>
    </View>
  );
}

const z = StyleSheet.create({
  colonnes: { flex: 1, flexDirection: 'row', gap: 16 },
  case: { position: 'absolute', padding: 2 },
  piece: { flex: 1, borderRadius: 4, padding: 6, borderWidth: 2, borderColor: 'transparent', backgroundColor: c.surface },
  calque: { position: 'absolute', left: 0, top: 0, pointerEvents: 'none' },
  noeud: { position: 'absolute', width: 90, alignItems: 'center', gap: 2 },
  rond: { width: RAYON * 2, height: RAYON * 2, borderRadius: RAYON, borderWidth: 2, alignItems: 'center', justifyContent: 'center' },
  etiquette: { color: c.encre, fontSize: 12, textAlign: 'center' },
  qualite: { position: 'absolute', width: 34, textAlign: 'center', color: c.encre, fontSize: 12, backgroundColor: c.fond, borderRadius: 6, pointerEvents: 'none' },
});
