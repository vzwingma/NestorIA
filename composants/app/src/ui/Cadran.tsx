// Le cadran de la consigne (EXPERIENCE.md, DESIGN.md) : seul le curseur glisse.
import { useRef, useState } from 'react';
import { PanResponder, Pressable, StyleSheet, Text, View } from 'react-native';
import Svg, { Circle, Path } from 'react-native-svg';
import { COURSE, degres, placeSurArc, pointSurArc, valeurAuDoigt } from '../domaine/chauffage';
import type { LimitesConsigne } from '../domaine/types';
import { c } from '../theme';

const TAILLE = 280;
const CENTRE = TAILLE / 2;
const RAYON = 122;
const PRISE = 32;
const SEUIL = 6;

function arc(jusqua: number) {
  const a = pointSurArc(0, RAYON, CENTRE);
  const b = pointSurArc(jusqua, RAYON, CENTRE);
  return `M ${a.x} ${a.y} A ${RAYON} ${RAYON} 0 ${COURSE * jusqua > 180 ? 1 : 0} 1 ${b.x} ${b.y}`;
}

export function Cadran({
  titre, valeur, limites, accent, grise, bloque, viser, choisir, annuler, changer,
}: Readonly<{
  titre: string;
  valeur?: number;
  /** Sans limites, la consigne se lit seulement (hub plus ancien). */
  limites?: LimitesConsigne;
  accent: string;
  grise: boolean;
  /** Maison injoignable : lisible, sans réglage. */
  bloque: boolean;
  viser: (v: number) => void;
  choisir: (v: number) => void;
  annuler: () => void;
  changer: (pas: number) => void;
}>) {
  const reglable = !!limites && !grise && !bloque && valeur !== undefined;
  const place = limites && valeur !== undefined ? placeSurArc(valeur, limites) : 0;
  const curseur = pointSurArc(place, RAYON, CENTRE);
  const [glisse, setGlisse] = useState(false);
  // Créé une seule fois : ce qui change passe par cette référence.
  const vif = useRef({ x: 0, y: 0, bouge: false, curseur, limites, reglable, viser, choisir, annuler });
  Object.assign(vif.current, { curseur, limites, reglable, viser, choisir, annuler });
  const [main] = useState(() => {
    const sous = (pageX: number, pageY: number) =>
      valeurAuDoigt(pageX - vif.current.x - CENTRE, pageY - vif.current.y - CENTRE, vif.current.limites!);
    return PanResponder.create({
      // Toucher l'arc ailleurs que sur le curseur ne fait rien (AD-52).
      onStartShouldSetPanResponder: (e) => {
        const { locationX, locationY } = e.nativeEvent;
        const { curseur: p, reglable: oui } = vif.current;
        return oui && Math.hypot(locationX - p.x, locationY - p.y) <= PRISE;
      },
      onPanResponderTerminationRequest: () => false,
      onPanResponderGrant: (e) => {
        vif.current.x = e.nativeEvent.pageX - e.nativeEvent.locationX;
        vif.current.y = e.nativeEvent.pageY - e.nativeEvent.locationY;
        vif.current.bouge = false;
        setGlisse(true);
      },
      // Un appui sans glissement ne change rien, même près du curseur.
      onPanResponderMove: (e, geste) => {
        if (!vif.current.bouge && Math.hypot(geste.dx, geste.dy) < SEUIL) return;
        vif.current.bouge = true;
        vif.current.viser(sous(e.nativeEvent.pageX, e.nativeEvent.pageY));
      },
      onPanResponderRelease: (e) => {
        setGlisse(false);
        if (vif.current.bouge) vif.current.choisir(sous(e.nativeEvent.pageX, e.nativeEvent.pageY));
      },
      onPanResponderTerminate: () => {
        setGlisse(false);
        if (vif.current.bouge) vif.current.annuler();
      },
    });
  });
  const [entier, decimale] = valeur === undefined ? ['–', ''] : [String(Math.trunc(valeur)), `,${Math.round(Math.abs(valeur % 1) * 10)}°`];
  const lu = valeur === undefined ? 'inconnue' : `${degres(valeur).replace('°', '')} degrés`;

  return (
    <View testID="cadran" style={[s.tout, grise && s.grise]}>
      {/* La surface de prise est seule à toucher : ses coordonnées sont celles du cadran. */}
      <View style={s.fond} {...main.panHandlers}>
        <Svg width={TAILLE} height={TAILLE} pointerEvents="none">
          <Circle cx={CENTRE} cy={CENTRE} r={104} fill="#2A3350" stroke="#1A2240" strokeWidth={2} />
          <Path d={arc(1)} stroke="#1F3157" strokeWidth={18} strokeLinecap="round" fill="none" />
          {place > 0 && <Path d={arc(place)} stroke={accent} strokeWidth={18} strokeLinecap="round" fill="none" />}
          {!!limites && valeur !== undefined && (
            <>
              <Circle testID="curseur-consigne" cx={curseur.x} cy={curseur.y} r={glisse ? 24 : 20} fill={accent} opacity={0.3} />
              <Circle cx={curseur.x} cy={curseur.y} r={13} fill={accent} />
            </>
          )}
        </Svg>
      </View>
      <View style={s.centre} pointerEvents="box-none">
        <View
          accessible
          accessibilityRole={reglable ? 'adjustable' : 'text'}
          accessibilityLabel={`${titre}, ${lu}${reglable ? ', réglable' : ''}`}
          accessibilityActions={reglable ? [{ name: 'increment' }, { name: 'decrement' }] : undefined}
          onAccessibilityAction={(e) => changer(e.nativeEvent.actionName === 'increment' ? 1 : -1)}
          pointerEvents="none"
          style={s.lecture}
        >
          <Text style={s.titre}>{titre.toUpperCase()}</Text>
          <Text testID="consigne" style={s.valeur}>
            {entier}
            <Text style={[s.decimale, { color: accent }]}>{decimale}</Text>
          </Text>
        </View>
        {!!limites && (
          <View style={s.boutons}>
            {([['−', 'Baisser', -1], ['+', 'Monter', 1]] as const).map(([signe, nom, sens]) => (
              <Pressable
                key={signe}
                accessibilityRole="button"
                accessibilityLabel={nom}
                accessibilityState={{ disabled: !reglable }}
                disabled={!reglable}
                onPress={() => changer(sens)}
                style={[s.bouton, { borderColor: accent }]}
              >
                <Text style={s.signe}>{signe}</Text>
              </Pressable>
            ))}
          </View>
        )}
      </View>
    </View>
  );
}

const s = StyleSheet.create({
  tout: { width: TAILLE, height: TAILLE, alignSelf: 'center' },
  grise: { opacity: 0.45 },
  // « touchAction » : sur le web, le doigt sur le cadran ne fait pas défiler la page.
  fond: { position: 'absolute', top: 0, left: 0, width: TAILLE, height: TAILLE, touchAction: 'none' } as object,
  centre: { position: 'absolute', top: 58, left: 50, right: 50, alignItems: 'center', gap: 8 },
  lecture: { alignItems: 'center' },
  titre: { color: c.encreDouce, fontSize: 12, letterSpacing: 2 },
  valeur: { color: c.encre, fontSize: 72, lineHeight: 80, fontWeight: '700' },
  decimale: { fontSize: 30 },
  boutons: { flexDirection: 'row', gap: 32 },
  bouton: { width: 52, height: 52, borderRadius: 26, borderWidth: 2, alignItems: 'center', justifyContent: 'center', backgroundColor: c.controle },
  signe: { color: c.encre, fontSize: 28, lineHeight: 32 },
});
