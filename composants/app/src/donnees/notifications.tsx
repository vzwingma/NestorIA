// L'inscription de ce téléphone auprès du hub (E06 AD-46, AD-47).
import { useQuery } from '@tanstack/react-query';
import { router } from 'expo-router';
import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';
import { aRenouveler, proposerCarte, type Inscription, type Permission } from '../domaine/notifications';
import { suffit } from '../domaine/role';
import { phraseDeRefus, PHRASE_PERDUE } from '../domaine/refus';
import { useMaison } from './maison';
import * as stockage from './stockage';
import * as telephone from './telephone';

interface Valeur {
  /** Le hub sait envoyer, et cette personne reçoit les alertes (AD-64). */
  offertes: boolean;
  carte: boolean;
  inscription: Inscription | null;
  permission: Permission;
  message: string | null;
  activer: () => Promise<void>;
  plusTard: () => void;
  couper: () => Promise<void>;
  essayer: () => Promise<void>;
}

const Contexte = createContext<Valeur | null>(null);

export function useNotifications(): Valeur {
  const v = useContext(Contexte);
  if (!v) throw new Error('hors des notifications');
  return v;
}

export function FournisseurNotifications({ children }: Readonly<{ children: ReactNode }>) {
  const m = useMaison();
  const [inscription, setInscription] = useState<Inscription | null>(null);
  const [permission, setPermission] = useState<Permission>('a-demander');
  const [message, setMessage] = useState<string | null>(null);
  const [appui, setAppui] = useState<telephone.Appui | null>(null);
  const { requete } = m;
  const admis = suffit(m.role, 'utilisateur');
  const pret = telephone.disponible && m.acces === 'ok' && !m.injoignable && !!m.maison && !!m.voie && m.voie !== 'aucune';

  useEffect(() => {
    if (!telephone.disponible) return;
    void (async () => {
      setInscription((await stockage.lire<Inscription>('notifications')) ?? { id: telephone.identifiant() });
      setPermission(await telephone.permission());
    })();
  }, [m.actif]);

  const hub = useQuery({
    queryKey: ['notifications', m.voie],
    queryFn: async () => {
      const r = await requete<{ reglees: boolean }>('/notifications');
      if (r?.statut !== 200) throw new Error('/notifications');
      return r.corps.reglees;
    },
    enabled: pret && admis,
    retry: false,
  });
  const offertes = telephone.disponible && admis && hub.data === true;

  const garder = useCallback((i: Inscription) => {
    setInscription(i);
    stockage.garder('notifications', i);
  }, []);

  // Un téléphone appairé s'inscrit sous son identifiant au registre (E05
  // AD-60). Le hub retire l'ancienne inscription de la même adresse.
  useEffect(() => {
    if (m.appareilId && inscription && inscription.id !== m.appareilId) garder({ id: m.appareilId, choix: inscription.choix, adresse: inscription.adresse });
  }, [m.appareilId, inscription, garder]);

  /** Envoie au hub l'adresse et le choix ; dit pourquoi en cas d'échec. */
  const inscrire = useCallback(
    async (i: Inscription, adresse: string, actives: boolean) => {
      const r = await requete(`/notifications/appareils/${i.id}`, { methode: 'PUT', corps: { adresse, actives } });
      if (r?.statut === 200) {
        garder({ ...i, choix: actives ? 'activees' : 'coupees', adresse, inscritLe: Date.now() });
        return true;
      }
      setMessage(r ? phraseDeRefus(r.statut, (r.corps as { motif?: string }).motif) : PHRASE_PERDUE);
      return false;
    },
    [requete, garder],
  );

  // À l'ouverture : adresse changée ou plus d'une semaine.
  useEffect(() => {
    if (!pret || !offertes || inscription?.choix !== 'activees' || permission !== 'accordee') return;
    void (async () => {
      const a = await telephone.adresse();
      if (a && aRenouveler(inscription, a, Date.now())) await inscrire(inscription, a, true);
    })();
  }, [pret, offertes, inscription, permission, inscrire]);

  useEffect(
    () =>
      telephone.surAdresse((a) => {
        if (inscription && aRenouveler(inscription, a, Date.now())) void inscrire(inscription, a, true);
      }),
    [inscription, inscrire],
  );

  useEffect(() => telephone.surAppui(setAppui), []);
  // L'onglet Alertes n'existe qu'une fois l'accès lu.
  useEffect(() => {
    if (!appui || m.acces !== 'ok') return;
    router.push({ pathname: '/alertes', params: { alerte: appui.alerte, texte: appui.texte } });
    setAppui(null);
  }, [appui, m.acces]);

  const activer = useCallback(async () => {
    if (!inscription) return;
    setMessage(null);
    const p = await telephone.demander();
    setPermission(p);
    if (p !== 'accordee') return garder({ ...inscription, choix: 'activees' });
    const a = await telephone.adresse();
    if (!a) return setMessage("Android n'a pas donné d'adresse. Vérifiez internet et réessayez.");
    await inscrire(inscription, a, true);
  }, [inscription, garder, inscrire]);

  const plusTard = useCallback(() => {
    if (inscription) garder({ ...inscription, choix: 'plus-tard' });
  }, [inscription, garder]);

  const couper = useCallback(async () => {
    if (!inscription) return;
    setMessage(null);
    if (inscription.adresse) await inscrire(inscription, inscription.adresse, false);
    else garder({ ...inscription, choix: 'coupees' });
  }, [inscription, garder, inscrire]);

  const essayer = useCallback(async () => {
    if (!inscription) return;
    setMessage(null);
    const r = await requete(`/notifications/appareils/${inscription.id}/essai`, { methode: 'POST' });
    if (r?.statut === 200) return setMessage('Notification d’essai envoyée.');
    setMessage(r ? phraseDeRefus(r.statut, (r.corps as { motif?: string }).motif) : PHRASE_PERDUE);
  }, [inscription, requete]);

  const valeur = useMemo(
    () => ({
      offertes, carte: proposerCarte(offertes, inscription), inscription, permission, message, activer, plusTard, couper, essayer,
    }),
    [offertes, inscription, permission, message, activer, plusTard, couper, essayer],
  );
  return <Contexte.Provider value={valeur}>{children}</Contexte.Provider>;
}
