// Supervision, appareils, profils et tarif en images (E06 AD-101).
import { Text, View } from 'react-native';
import Svg, { Line, Path } from 'react-native-svg';
import {
  dateEcrite, duree, ecrit, enMinutes, heure, nomDe, nomProfil, pourcent, variation,
  type Lecture, type Mesure, type Ouverture, type Profil, type Supervision as Lue, type Tarif as LuTarif,
} from '../../domaine/configuration';
import { accents, c } from '../../theme';
import type { Couleur } from '../../domaine/types';
import { Icone, type NomIcone, s } from '../base';
import { Carte, ICONES, k, Large, Ligne, Note } from './commun';

/** La zone rouge est celle qui alerte ; le seuil est aussi écrit. */
function Jauge({ icone, nom, seuil, max, unite, bas = false, note }: Readonly<{ icone: NomIcone; nom: string; seuil: number; max: number; unite: string; bas?: boolean; note?: string }>) {
  const part = Math.min(1, Math.max(0, seuil / max));
  const rouge = '#C4475A';
  const vert = '#24523A';
  return (
    <View testID={`jauge-${nom}`} style={{ gap: 6 }}>
      <View style={k.ligne}>
        <Icone name={icone} size={20} color={c.aVenir} />
        <Text style={[s.texte, { flex: 1 }]}>{nom}</Text>
        <Text style={k.fort}>{`${bas ? 'sous' : 'dès'} ${ecrit(seuil)}${unite}`}</Text>
      </View>
      <View style={{ flexDirection: 'row', height: 14, borderRadius: 7, overflow: 'hidden' }}>
        <View style={{ flex: part, backgroundColor: bas ? rouge : vert }} />
        <View style={{ flex: 1 - part, backgroundColor: bas ? vert : rouge }} />
      </View>
      {!!note && <Text style={s.doux}>{note}</Text>}
    </View>
  );
}

/** Un bloc de même largeur que les autres de sa rangée (AD-102). */
function Pas({ icone, titre, texte, fond, encre }: Readonly<{ icone: NomIcone; titre: string; texte: string; fond: string; encre: string }>) {
  return (
    <View style={[k.ligne, { flex: 1, minWidth: 0, backgroundColor: fond, borderRadius: 12, paddingHorizontal: 12, paddingVertical: 8 }]}>
      <Icone name={icone} size={20} color={encre} />
      <View>
        <Text style={[k.fort, { color: encre }]}>{titre}</Text>
        <Text style={{ color: encre, fontSize: 13 }}>{texte}</Text>
      </View>
    </View>
  );
}

function Ouvertures({ l, ouvertures }: Readonly<{ l: Lecture; ouvertures: Ouverture[] }>) {
  const memes = new Map<string, Ouverture[]>();
  for (const o of ouvertures) {
    const cle = JSON.stringify([o.alerteSecondes, o.rappelsSecondes, o.attenteRetourSecondes]);
    memes.set(cle, [...(memes.get(cle) ?? []), o]);
  }
  return (
    <Carte titre="Ouvertures oubliées" note="Temps écoulé depuis l’ouverture">
      {[...memes].map(([cle, groupe]) => {
        const o = groupe[0];
        return (
          <View key={cle} style={{ gap: 6 }}>
            <Text style={k.fort}>{groupe.map((x) => nomDe(l, x.equipementId)).join(', ')}</Text>
            <View style={{ flexDirection: 'row', gap: 6, alignItems: 'stretch' }}>
              <Pas icone="window-open-variant" titre="Ouverture" texte="le délai démarre" fond={c.surface} encre={c.encre} />
              <Pas icone="bell-alert-outline" titre={duree(o.alerteSecondes)} texte="alerte" fond={c.attention} encre="#1A1503" />
              {o.rappelsSecondes?.map((r) => <Pas key={r} icone="bell-ring-outline" titre={duree(r)} texte="rappel" fond={c.controle} encre={c.encre} />)}
            </View>
            {o.attenteRetourSecondes !== undefined && (
              <Text style={s.doux}>{`Maison vide : attend ${duree(o.attenteRetourSecondes)} qu’un téléphone retrouve le Wi-Fi.`}</Text>
            )}
          </View>
        );
      })}
      <Text style={s.doux}>Maison vide, les autres ouvertures préviennent aussitôt.</Text>
    </Carte>
  );
}

export function Supervision({ l, donnees }: Readonly<{ l: Lecture; donnees: Lue }>) {
  const { zigbee: z, raspberryPi: p } = donnees;
  const silences: [string, string, number][] = [
    ['capteur_climat', 'Capteur de température', z.silenceClimatHeures], ['capteur_ouverture', 'Capteur d’ouverture', z.silenceOuvertureHeures],
    ['lumiere', 'Lumière ou prise hors réseau', z.lumiereHorsReseauHeures],
  ];
  const utc = enMinutes(donnees.sauvegarde.heureUtc);
  const piece = l.pieces.find((x) => x.id === z.coordinateur?.pieceId);
  return (
    <>
      <View style={k.grille}>
        <View style={{ flexGrow: 1, flexBasis: 300 }}>
          <Carte titre="Raspberry Pi" note="Alerte quand la mesure entre dans le rouge">
            <Jauge icone="memory" nom="Mémoire" seuil={p.memoirePct} max={100} unite=" %" />
            <Jauge icone="chip" nom="Processeur" seuil={p.processeurPct} max={100} unite=" %" />
            <Jauge icone="thermometer" nom="Température" seuil={p.temperatureC} max={100} unite=" °C" />
            <Jauge icone="harddisk" nom="Disque" seuil={p.disquePct} max={100} unite=" %" />
          </Carte>
        </View>
        <View style={{ flexGrow: 1, flexBasis: 300 }}>
          <Carte titre="Équipements Zigbee" note="Alerte quand la mesure entre dans le rouge">
            <Jauge icone="battery-20" nom="Pile" seuil={z.pileFaiblePct} max={100} unite=" %" bas note={`L’alerte se termine à ${z.pileFaiblePct + 5} %.`} />
            <Jauge icone="signal" nom="Qualité du lien, sur 255" seuil={z.lienFaibleLqi} max={255} unite="" bas />
            <View style={k.trait} />
            <Text style={k.fort}>Sans nouvelles depuis</Text>
            {silences.map(([type, nom, heures]) => <Ligne key={type} icone={ICONES[type]} texte={`${nom} : ${duree(heures * 3600)}`} />)}
          </Carte>
        </View>
      </View>
      {!!donnees.ouvertures?.length && <Ouvertures l={l} ouvertures={donnees.ouvertures} />}
      <View style={k.grille}>
        <Note icone="content-save-outline" titre="Sauvegarde chaque nuit" texte={`À ${heure(utc + 60)} en hiver, ${heure(utc + 120)} en été, heure de Paris.`} />
        {piece && <Note icone="access-point" titre="Clé Zigbee ConBee" texte={`Placée dans la pièce ${piece.nom} sur la carte.`} />}
      </View>
    </>
  );
}

function Boite({ icone, titre, texte }: Readonly<{ icone: NomIcone; titre: string; texte: string }>) {
  return <View style={{ flex: 1, flexDirection: 'row' }}><Note icone={icone} titre={titre} texte={texte} /></View>;
}

export function Appareils({ mesures }: Readonly<{ mesures: Mesure[] }>) {
  return (
    <Carte titre="Reconnus par leur nom" note="Le hub demande à la Freebox si l’appareil portant ce nom est connecté">
      {mesures.map((m) => (
        <View key={m.cle} testID={`appareil-${m.cle}`} style={[k.ligne, { gap: 12 }]}>
          <Boite icone="router-wireless" titre={m.nomFreebox} texte="Nom dans Freebox OS" />
          <Icone name="arrow-right" size={26} color={c.encreDouce} />
          <Boite icone={m.cle === 'nas' ? 'nas' : 'television-play'} titre={m.nom} texte="Nom dans NestorIA" />
        </View>
      ))}
      <Ligne icone="alert-circle-outline" texte="Si vous renommez un appareil dans Freebox OS, changez aussi ce nom ici." doux />
    </Carte>
  );
}

const ROLES: Record<string, string> = { administrateur: 'Administrateur', utilisateur: 'Utilisateur', invite: 'Invité' };
/** Les droits de la story 6.9, qui viennent du code et pas du fichier. */
const DROITS: [string, string[]][] = [
  ['Voir la maison, commander les équipements', ['Oui', 'Oui', 'Oui']],
  ['Changer le mode, l’Été, les scénarios', ['Oui', 'Oui', 'Voir']],
  ['Alertes et notifications', ['Oui', 'Oui', 'Non']],
  ['Technique, Zigbee, configuration, journal', ['Oui', 'Non', 'Non']],
];
const SIGNES: Record<string, [NomIcone, string]> = { Oui: ['check-circle', c.presents], Non: ['minus', c.absents], Voir: ['eye-outline', c.aVenir] };

export function Profils({ profils }: Readonly<{ profils: Profil[] }>) {
  return (
    <>
      <View style={k.grille}>
        {profils.map((p, i) => {
          const a = accents[p.couleur as Couleur] ?? { fond: c.surface, encre: c.encre };
          return (
            <View key={nomProfil(p, i)} style={{ flexGrow: 1, flexBasis: 200, borderRadius: 18, overflow: 'hidden', backgroundColor: c.bandeau }}>
              <View style={[k.ligne, { backgroundColor: a.fond, padding: 14, gap: 12 }]}>
                <Icone name={p.alias === 'tablette' ? 'tablet' : 'account-circle'} size={40} color={a.encre} />
                <View>
                  <Text style={[k.fort, { color: a.encre, fontSize: 18 }]}>{nomProfil(p, i)}</Text>
                  <Text style={{ color: a.encre }}>{ROLES[p.role] ?? p.role}</Text>
                </View>
              </View>
              <Text style={[s.texte, { padding: 14 }]}>{`Accent ${p.couleur}`}</Text>
            </View>
          );
        })}
      </View>
      <Carte titre="Ce que permet chaque rôle">
        <Large largeur={560}>
          <View style={k.rang}>
            <Text style={[k.fort, { flex: 2 }]}>Droits</Text>
            {Object.values(ROLES).map((r) => <Text key={r} style={[k.fort, k.case]}>{r}</Text>)}
          </View>
          {DROITS.map(([droit, valeurs]) => (
            <View key={droit} testID="droit" style={{ gap: 10 }}>
              <View style={k.trait} />
              <View style={k.rang}>
                <Text style={[s.texte, { flex: 2 }]}>{droit}</Text>
                {valeurs.map((v, i) => (
                  <View key={Object.keys(ROLES)[i]} accessible accessibilityLabel={v} style={k.case}>
                    <Icone name={SIGNES[v][0]} size={22} color={SIGNES[v][1]} />
                  </View>
                ))}
              </View>
            </View>
          ))}
        </Large>
        <Text style={s.doux}>Une personne sans profil a les droits d’un invité.</Text>
      </Carte>
    </>
  );
}

const W = 900;
const H = 220;

/** Le prix en marches, placé selon les dates ; l'échelle ne part pas de zéro. */
function Courbe({ tarifs }: Readonly<{ tarifs: LuTarif[] }>) {
  const dates = tarifs.map((t) => Date.parse(t.depuis));
  const de = dates[0];
  // Le dernier prix court encore : un dixième de la durée lui est laissé.
  const fin = dates.at(-1)! + Math.max((dates.at(-1)! - de) / 10, 30 * 86_400_000);
  const prix = tarifs.map((t) => t.kwhEur);
  const bas = Math.min(...prix);
  const haut = Math.max(...prix);
  const marge = (haut - bas) / 5 || 0.01;
  const x = (t: number) => ((t - de) / (fin - de)) * W;
  const y = (v: number) => H - ((v - bas + marge) / (haut - bas + 2 * marge)) * H;
  const trace = tarifs.map((t, i) => `${i ? 'L' : 'M'} ${x(dates[i])} ${y(t.kwhEur)} L ${x(dates[i + 1] ?? fin)} ${y(t.kwhEur)}`).join(' ');
  const centimes = (v: number) => `${ecrit(v * 100, 2)} c€`;
  return (
    <View testID="courbe-tarif" accessible accessibilityLabel={`Prix du kWh, de ${centimes(bas)} à ${centimes(haut)}`} style={{ gap: 4 }}>
      <Text style={s.doux}>{`Plus haut : ${centimes(haut)}`}</Text>
      <Svg width="100%" height={H} viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none">
        {[bas, haut].map((v) => <Line key={v} x1={0} x2={W} y1={y(v)} y2={y(v)} stroke={c.trait} strokeWidth={1} />)}
        <Path d={`${trace} L ${W} ${H} L 0 ${H} Z`} fill={c.controle} />
        <Path d={trace} fill="none" stroke={c.attention} strokeWidth={3} />
      </Svg>
      <Text style={s.doux}>{`Plus bas : ${centimes(bas)}`}</Text>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
        <Text style={s.doux}>{dateEcrite(tarifs[0].depuis)}</Text>
        <Text style={s.doux}>{dateEcrite(tarifs.at(-1)!.depuis)}</Text>
      </View>
    </View>
  );
}

export function Tarif({ tarifs }: Readonly<{ tarifs: LuTarif[] }>) {
  const tries = [...tarifs].sort((a, b) => a.depuis.localeCompare(b.depuis));
  const dernier = tries.at(-1);
  if (!dernier) return <Text style={s.doux}>Aucun tarif.</Text>;
  const ecart = variation(tries, tries.length - 1);
  const evolution = ecart === null ? '' : ', ' + pourcent(ecart);
  const chiffres: [string, string, string][] = [
    ['Prix du kWh, TTC', `${ecrit(dernier.kwhEur, 4)} €`, `Depuis le ${dateEcrite(dernier.depuis)}${evolution}`],
  ];
  if (dernier.abonnementAnEur !== undefined) {
    chiffres.push(['Abonnement, TTC', `${ecrit(dernier.abonnementAnEur, 2)} €`, `Par an, soit ${ecrit(dernier.abonnementAnEur / 12, 2)} € par mois`]);
  }
  return (
    <>
      <View style={k.grille}>
        {chiffres.map(([titre, valeur, note]) => (
          <View key={titre} style={{ flexGrow: 1, flexBasis: 220 }}>
            <Carte>
              <Text style={s.doux}>{titre}</Text>
              <Text style={[k.fort, { fontSize: 30 }]}>{valeur}</Text>
              <Text style={s.doux}>{note}</Text>
            </Carte>
          </View>
        ))}
      </View>
      <Carte titre="Le prix du kWh" note="En centimes d’euro ; l’échelle ne part pas de zéro">
        <Courbe tarifs={tries} />
      </Carte>
      <Carte titre="Tous les tarifs">
        {tries.map((t, i) => ({ t, v: variation(tries, i) })).reverse().map(({ t, v }) => (
          <View key={t.depuis} testID="tarif" style={k.rang}>
            <Text style={[s.texte, { flex: 1 }]}>{dateEcrite(t.depuis)}</Text>
            <Text style={k.fort}>{`${ecrit(t.kwhEur * 100, 3)} c€`}</Text>
            <Text style={[s.doux, { width: 70, textAlign: 'right' }]}>{v === null ? '' : pourcent(v)}</Text>
          </View>
        ))}
      </Carte>
    </>
  );
}
