// Pièces, équipements et groupes en images (E06 AD-101).
import type { ReactNode } from 'react';
import { Text, View } from 'react-native';
import { estLumiere, pluriel } from '../../domaine/affichage';
import type { Equipement, Groupe, Lecture } from '../../domaine/configuration';
import type { Equipement as DuHub } from '../../domaine/types';
import { c } from '../../theme';
import { Icone, s } from '../base';
import { Disposition } from '../Plan';
import { Carte, ICONES, k, Large, Ligne, TYDOM } from './commun';

const COLONNES: [string, string[]][] = [
  ['Lumières', ['lumiere', 'lumiere_switch', 'prise']], ['Volets', ['volet']], ['Températures', ['capteur_climat', 'thermostat']],
  ['Ouvertures', ['capteur_ouverture']], ['Interrupteurs', ['bouton']],
];

/** Une pièce du plan : son rang, son nom et ce qu'elle contient, par type. */
function dessinerPiece(p: { id: string; nom: string; ordre?: number }, ici: Equipement[], place: object) {
  const comptes = new Map<string, number>();
  for (const e of ici) {
    const type = estLumiere(e as unknown as DuHub) || e.type === 'prise' ? 'lumiere' : e.type;
    comptes.set(type, (comptes.get(type) ?? 0) + 1);
  }
  return (
    <View key={p.id} style={[{ padding: 3 }, place]}>
      <View style={{ flex: 1, backgroundColor: c.surface, borderRadius: 8, padding: 10, gap: 8 }}>
        <Text style={k.fort}>{`${p.ordre}. ${p.nom}`}</Text>
        <View style={k.grille}>
          {[...comptes].map(([type, n]) => (
            <View key={type} style={k.ligne}>
              <Icone name={ICONES[type] ?? 'help-circle-outline'} size={24} color={c.aVenir} />
              <Text style={k.fort}>{n}</Text>
            </View>
          ))}
        </View>
      </View>
    </View>
  );
}

export function Pieces({ l }: Readonly<{ l: Lecture }>) {
  const legende: [string, string][] = [
    ['lumiere', 'Lumières et prises'], ['volet', 'Volets'], ['capteur_climat', 'Température et humidité'],
    ['capteur_ouverture', 'Ouvertures'], ['thermostat', 'Chauffage'], ['bouton', 'Interrupteur'],
  ];
  return (
    <Carte>
      <Disposition
        pieces={l.pieces}
        contour={c.trait}
        hauteur={440}
        repere="plan-configuration"
        rendre={(p, place) => dessinerPiece(p, l.equipements.filter((e) => e.pieceId === p.id), place)}
      />
      <View style={k.grille}>
        {legende.map(([type, texte]) => <Ligne key={type} icone={ICONES[type]} texte={texte} couleur={c.encreDouce} doux />)}
      </View>
      <Text style={s.doux}>Le numéro donne l’ordre des pièces dans les listes.</Text>
    </Carte>
  );
}

const court = (nom: string) => nom.replace('Prise Lumière', 'Prise').replace('Prise Veilleuse', 'Veilleuse').replace('Temp+H ', '');

function Pastille({ e }: Readonly<{ e: Equipement }>) {
  const tydom = e.protocole === 'tydom';
  return (
    <View
      accessible
      accessibilityLabel={`${e.nom}, ${tydom ? 'Tydom' : 'Zigbee'}${e.murale ? ', peut être coupée au mur' : ''}`}
      style={[k.ligne, { backgroundColor: c.surface, borderRadius: 10, padding: 8 }]}
    >
      <Icone name={ICONES[e.type] ?? 'help-circle-outline'} size={18} color={tydom ? TYDOM : c.aVenir} />
      <Text style={[s.texte, { flexShrink: 1, fontSize: 14 }]}>{court(e.nom)}</Text>
      {e.murale && <Icone name="light-switch" size={17} color={c.encreDouce} />}
    </View>
  );
}

export function Equipements({ l }: Readonly<{ l: Lecture }>) {
  const tydom = l.equipements.filter((e) => e.protocole === 'tydom').length;
  const rangees = l.pieces.length
    ? l.pieces.map((p) => ({ id: p.id, nom: p.nom, ici: l.equipements.filter((e) => e.pieceId === p.id) }))
    : [{ id: '', nom: 'Maison', ici: l.equipements }];
  const autres = l.equipements.filter((e) => !rangees.some((r) => r.ici.includes(e)));
  if (autres.length) rangees.push({ id: 'autre', nom: 'Pièce inconnue', ici: autres });
  return (
    <>
      <View style={k.grille}>
        <Ligne icone="circle" texte={`Zigbee : ${l.equipements.length - tydom}`} doux />
        <Ligne icone="circle" texte={`Box Tydom : ${tydom}`} couleur={TYDOM} doux />
        <Ligne icone="light-switch" texte="Peut être coupée au mur, sans alerte" couleur={c.encreDouce} doux />
      </View>
      <Carte>
        <Large largeur={720}>
          <View style={k.rang}>
            <View style={{ width: 104 }} />
            {COLONNES.map(([nom]) => <Text key={nom} style={[k.fort, k.case]}>{nom}</Text>)}
          </View>
          {rangees.map((r) => (
            <View key={r.id} testID="rangee" style={{ gap: 10 }}>
              <View style={k.trait} />
              <View style={k.rang}>
                <Text style={[k.fort, { width: 104 }]}>{r.nom}</Text>
                {COLONNES.map(([nom, types]) => (
                  <View key={nom} style={k.case}>
                    {r.ici.filter((e) => types.includes(e.type)).map((e) => <Pastille key={e.id} e={e} />)}
                  </View>
                ))}
              </View>
            </View>
          ))}
        </Large>
      </Carte>
    </>
  );
}

export function Groupes({ l }: Readonly<{ l: Lecture }>) {
  const groupes = new Map(l.groupes.map((g) => [g.id, g]));
  const inclus = new Set(l.groupes.flatMap((g) => g.membres));
  const equipements = new Map(l.equipements.map((e) => [e.id, e]));
  /** « vus » : un groupe qui se contient ne boucle pas. */
  const bloc = (g: Groupe, niveau: number, vus: Set<string>): ReactNode => {
    const dedans = new Set([...vus, g.id]);
    const piece = l.pieces.find((p) => p.id === g.pieceId);
    const note = [pluriel(g.membres.length, 'membre'), piece && `groupe de la pièce ${piece.nom}`].filter(Boolean).join(' · ');
    return (
      <View
        key={g.id}
        testID={`groupe-${g.nom}`}
        style={{ flexGrow: 1, flexBasis: niveau ? 240 : '100%', backgroundColor: niveau % 2 ? c.surface : c.bandeau, borderColor: c.trait, borderWidth: 1, borderRadius: 18, padding: 14, gap: 10 }}
      >
        <Ligne icone={g.famille === 'volets' ? 'window-shutter' : 'lightbulb-group-outline'} texte={g.nom} />
        <Text style={s.doux}>{note}</Text>
        <View style={k.grille}>
          {g.membres.map((id) => {
            const sous = groupes.get(id);
            if (sous && !dedans.has(id)) return bloc(sous, niveau + 1, dedans);
            const e = equipements.get(id);
            return (
              <View key={id} style={{ backgroundColor: c.controle, borderRadius: 10, padding: 8 }}>
                <Ligne icone={ICONES[e?.type ?? ''] ?? 'help-circle-outline'} texte={e?.nom ?? sous?.nom ?? 'Équipement inconnu'} />
              </View>
            );
          })}
        </View>
      </View>
    );
  };
  return <View style={k.grille}>{l.groupes.filter((g) => !inclus.has(g.id)).map((g) => bloc(g, 0, new Set()))}</View>;
}
