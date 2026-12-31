// Scénarios et phases en images (E06 AD-101).
import { Text, View } from 'react-native';
import {
  conditions, COUCHER, enMinutes, famille, heure, journee, NOMS_PHASES, nomDe, ORDRE_PHASES, place, PROTECTIONS, valeur,
  type Action, type Colonne, type Famille, type Lecture, type Phase as Lue, type Saison, type Scenario,
} from '../../domaine/configuration';
import { c, phases as couleurs } from '../../theme';
import { Icone, type NomIcone, s } from '../base';
import { Carte, k, Large, Note, Phase } from './commun';

const FAMILLES: [Famille, string, NomIcone][] = [
  ['lumieres', 'Lumières', 'lightbulb-group-outline'], ['volets', 'Volets', 'window-shutter'], ['chauffage', 'Chauffage', 'radiator'],
];

type Pose = { s: Scenario; colonne: Colonne; heure?: string };

function Ordre({ a, l }: Readonly<{ a: Action; l: Lecture }>) {
  return (
    <View>
      <Text style={s.texte}>
        {`${nomDe(l, a.equipementId ?? a.groupeId)} `}
        <Text style={k.fort}>{valeur(a)}</Text>
      </Text>
      {a.variantes?.map((v) => (
        <Text key={JSON.stringify(v)} style={s.doux}>{`${valeur(a, v)} ${conditions(v.si).join(', ') || '(condition non reconnue)'}`}</Text>
      ))}
      {PROTECTIONS.filter(([cle]) => a[cle]).map(([cle, texte]) => <Text key={cle} style={s.doux}>{texte}</Text>)}
    </View>
  );
}

function Fiche({ pose, l, famille: f }: Readonly<{ pose: Pose; l: Lecture; famille: Famille }>) {
  const { s: sc, colonne } = pose;
  // Dans ces deux colonnes, la présence est déjà dite.
  const si = conditions(sc.si, colonne === 'presents' || colonne === 'absents' ? ['presence'] : []);
  const bouton = sc.quand.find((d) => d.bouton);
  return (
    <View testID={`fiche-${sc.nom}`} style={{ backgroundColor: c.surface, borderRadius: 12, padding: 10, gap: 4 }}>
      <Text style={s.doux}>{sc.nom}</Text>
      {!!pose.heure && <Text style={[k.fort, { color: c.attention }]}>{pose.heure}</Text>}
      {colonne === 'autre' && !!bouton && <Text style={[k.fort, { color: c.attention }]}>{`Appui ${bouton.appui ?? ''} sur ${nomDe(l, bouton.bouton)}`}</Text>}
      {sc.actions.filter((a) => famille(a) === f).map((a) => <Ordre key={JSON.stringify(a)} a={a} l={l} />)}
      {si.length > 0 && <Text style={[s.doux, { color: c.aVenir }]}>{`Si ${si.join(' et ')}`}</Text>}
      {!!sc.rejeu?.length && <Text style={s.doux}>{`Revu pendant : ${sc.rejeu.map((p) => NOMS_PHASES[p] ?? p).join(', ')}`}</Text>}
    </View>
  );
}

export function Scenarios({ l, scenarios, phases }: Readonly<{ l: Lecture; scenarios: Scenario[]; phases: Lue[] }>) {
  const poses: Pose[] = scenarios.flatMap((sc) => sc.quand.map((d) => ({ s: sc, ...place(d, phases) })));
  const fiches = (colonne: Colonne, f: Famille) =>
    poses
      .filter((p) => p.colonne === colonne && p.s.actions.some((a) => famille(a) === f))
      .map((p) => <Fiche key={`${p.s.id}-${p.heure ?? ''}`} pose={p} l={l} famille={f} />);
  const aPart: [Colonne, string][] = [['absents', 'Départ de la maison'], ['presents', 'Retour à la maison'], ['autre', 'Autres déclencheurs']];
  return (
    <>
      <Carte>
        <Large largeur={780}>
          <View style={k.rang}>
            <View style={{ width: 84 }} />
            {ORDRE_PHASES.map((p) => <View key={p} style={k.case}><Phase cle={p} /></View>)}
          </View>
          {FAMILLES.map(([f, nom, icone]) => (
            <View key={f} testID={`famille-${f}`} style={{ gap: 10 }}>
              <View style={k.trait} />
              <View style={k.rang}>
                <View style={{ width: 84, gap: 4 }}>
                  <Icone name={icone} size={24} color={c.aVenir} />
                  <Text style={k.fort}>{nom}</Text>
                </View>
                {ORDRE_PHASES.map((p) => <View key={p} style={k.case}>{fiches(p, f)}</View>)}
              </View>
            </View>
          ))}
        </Large>
      </Carte>
      {aPart.filter(([colonne]) => poses.some((p) => p.colonne === colonne)).map(([colonne, titre]) => (
        <Carte key={colonne} titre={titre}>
          <View style={k.grille}>
            {FAMILLES.flatMap(([f]) => fiches(colonne, f)).map((fiche) => <View key={fiche.key} style={{ flexGrow: 1, flexBasis: 240 }}>{fiche}</View>)}
          </View>
        </Carte>
      ))}
    </>
  );
}

function Barre({ nom, phases, jour, saison }: Readonly<{ nom: string; phases: Lue[]; jour: 'ouvre' | 'repos'; saison: Saison }>) {
  const tranches = journee(phases, jour, saison);
  const debuts = tranches.filter((t) => t.de > 0);
  return (
    <View testID={`barre-${saison}-${jour}`} style={{ gap: 4 }}>
      <Text style={k.fort}>{nom}</Text>
      <View style={{ flexDirection: 'row', height: 40, borderRadius: 12, overflow: 'hidden', borderWidth: 1, borderColor: c.trait }}>
        {tranches.map((t) => {
          const p = couleurs[t.cle] ?? couleurs.inconnue;
          return (
            <View key={t.de} style={{ flex: t.a - t.de, backgroundColor: p.fond, justifyContent: 'center', alignItems: 'center' }}>
              {t.a - t.de >= 130 && <Text numberOfLines={1} style={{ color: p.encre, fontWeight: '700', fontSize: 13 }}>{NOMS_PHASES[t.cle]}</Text>}
            </View>
          );
        })}
      </View>
      <Text style={s.doux}>{debuts.map((t) => `${NOMS_PHASES[t.cle]} ${heure(t.de)}`).join(' · ')}</Text>
    </View>
  );
}

export function Phases({ phases }: Readonly<{ phases: Lue[] }>) {
  const decalage = phases.find((p) => p.coucher)?.coucher;
  const tardives = phases.filter((p) => p.vacances || p.ete);
  const saisons: [Saison, string][] = [['hiver', 'Au cœur de l’hiver'], ['ete', 'Au cœur de l’été']];
  return (
    <>
      {saisons.map(([saison, titre]) => (
        <Carte key={saison} titre={titre} note={`Coucher du soleil vers ${heure(COUCHER[saison])}`}>
          <Barre nom="Jour ouvré" phases={phases} jour="ouvre" saison={saison} />
          <Barre nom="Jour de repos" phases={phases} jour="repos" saison={saison} />
        </Carte>
      ))}
      <View style={k.grille}>
        {tardives.map((p) => (
          <Note
            key={p.cle}
            icone="beach"
            titre="Vacances ou Été"
            texte={[
              p.vacances && `En Vacances, la phase ${NOMS_PHASES[p.cle]} ne commence pas avant ${heure(enMinutes(p.vacances))}.`,
              p.ete && `Avec l’Été, pas avant ${heure(enMinutes(p.ete))}.`,
            ].filter(Boolean).join(' ')}
          />
        ))}
        <Note icone="calendar-weekend" titre="Jours de repos" texte="Samedi, dimanche et jours fériés." />
        {decalage && (
          <Note
            icone="weather-sunset-down"
            titre="Début de la Soirée"
            texte={`Au coucher du soleil, ${decalage.hiver} min après en plein hiver, ${decalage.ete} min en plein été.`}
          />
        )}
      </View>
    </>
  );
}
