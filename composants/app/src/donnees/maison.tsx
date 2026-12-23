// L'état de la maison vu par l'application : lectures périodiques (E06 AD-3),
// commandes confirmées par le hub (AD-4) et accès du téléphone (AD-5).
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { AppState } from 'react-native';
import { appeler, DELAI_COMMANDE, type Reponse } from '../api/client';
import { PHRASE_PERDUE, phraseDeRefus } from '../domaine/refus';
import type { Alerte, Capacite, CarteZigbee, Couleur, Equipement, Groupe, Maison, ResultatGroupe, Statut } from '../domaine/types';
import { suivreLaCouleur } from './icone';
import { accesReseauLocal, HUB } from './reseau';
import * as stockage from './stockage';

const PERIODE = 5000;

type Acces = 'chargement' | 'aucun' | 'refuse' | 'ok';

export interface Valeur {
  acces: Acces;
  actif: boolean;
  reseauInterdit: boolean;
  maison: Maison | null;
  carte?: CarteZigbee;
  injoignable: boolean;
  couleur: Couleur;
  versionHub?: string;
  dureeMs?: number;
  attente: ReadonlySet<string>;
  message: string | null;
  delais: number[];
  relier: (jeton: string) => Promise<boolean>;
  commander: (e: Equipement, capacite: Capacite, valeur: boolean | number) => Promise<void>;
  commanderGroupe: (g: Groupe, capacite: Capacite, valeur: boolean | number) => Promise<void>;
  regler: (cle: 'mode' | 'ete', valeur: string) => Promise<void>;
  lireResolues: () => Promise<Alerte[]>;
  relire: () => void;
}

const Contexte = createContext<Valeur | null>(null);

export function useMaison(): Valeur {
  const v = useContext(Contexte);
  if (!v) throw new Error('hors de la maison');
  return v;
}

export function FournisseurMaison({ children }: Readonly<{ children: ReactNode }>) {
  const client = useQueryClient();
  const [acces, setAcces] = useState<Acces>('chargement');
  const [jeton, setJeton] = useState('');
  const [reseauInterdit, setReseauInterdit] = useState(false);
  const [cache, setCache] = useState<Maison | null>(null);
  const [couleur, setCouleur] = useState<Couleur>('jaune');
  const [versionHub, setVersionHub] = useState<string>();
  const [dureeMs, setDureeMs] = useState<number>();
  const [echecs, setEchecs] = useState(0);
  const [auPremierPlan, setAuPremierPlan] = useState(true);
  const [attente, setAttente] = useState<ReadonlySet<string>>(new Set());
  const [message, setMessage] = useState<string | null>(null);
  const [delais, setDelais] = useState<number[]>([]);
  const enCours = useRef(new Set<string>());

  useEffect(() => {
    void (async () => {
      setCache(await stockage.lire<Maison>('maison'));
      setCouleur((await stockage.lire<Couleur>('couleur')) ?? 'jaune');
      setDelais((await stockage.lire<number[]>('delais')) ?? []);
      setReseauInterdit(!(await accesReseauLocal()));
      const j = await stockage.lireJeton();
      setJeton(j ?? '');
      setAcces(j ? 'ok' : 'aucun');
    })();
    const abonnement = AppState.addEventListener('change', (s) => setAuPremierPlan(s === 'active'));
    return () => abonnement.remove();
  }, []);

  useEffect(() => {
    if (!message) return;
    const t = setTimeout(() => setMessage(null), 6000);
    return () => clearTimeout(t);
  }, [message]);

  /** Après un 401 : plus aucune requête avant un nouveau code (E06-REQ-14). */
  const perdreAcces = useCallback(async () => {
    setAcces('refuse');
    setJeton('');
    await client.cancelQueries();
    client.clear();
    await stockage.effacerJeton();
  }, [client]);

  const lireRoute = useCallback(
    async <T,>(j: string, chemin: string): Promise<T> => {
      const r = await appeler<T>(HUB, j, chemin);
      if (r?.statut === 401) await perdreAcces();
      if (r?.statut !== 200) throw new Error(chemin);
      return r.corps;
    },
    [perdreAcces],
  );

  const actif = acces === 'ok' && auPremierPlan;

  const lireTout = useCallback(async (): Promise<Maison> => {
    const debut = Date.now();
    try {
      // Une première lecture seule : après un 401, une seule requête est
      // refusée au journal du hub (E06-REQ-14).
      const s = await lireRoute<{ statuts: Statut[] }>(jeton, '/statuts');
      const [p, e, g, a] = await Promise.all([
        lireRoute<{ pieces: Maison['pieces'] }>(jeton, '/pieces'),
        lireRoute<{ equipements: Equipement[] }>(jeton, '/equipements'),
        lireRoute<{ groupes: Groupe[] }>(jeton, '/groupes'),
        lireRoute<{ alertes: Alerte[] }>(jeton, '/alertes?etat=ouverte'),
      ]);
      const maison: Maison = {
        pieces: p.pieces,
        equipements: e.equipements,
        groupes: g.groupes,
        statuts: s.statuts,
        alertes: a.alertes,
        luLe: new Date().toISOString(),
      };
      setEchecs(0);
      setDureeMs(Date.now() - debut);
      stockage.garder('maison', maison);
      return maison;
    } catch (error_) {
      setEchecs((n) => n + 1);
      throw error_;
    }
  }, [jeton, lireRoute]);

  const lecture = useQuery({
    queryKey: ['maison'],
    queryFn: lireTout,
    enabled: actif,
    retry: false,
    // Chaque seconde pendant un mouvement de volet.
    refetchInterval: (q) => (q.state.data?.equipements.some((e) => e.mouvement) ? 1000 : PERIODE),
  });
  const maison = lecture.data ?? cache;
  const injoignable = acces === 'ok' && (echecs >= 2 || (echecs === 1 && !lecture.data));

  const zigbee = useQuery({
    queryKey: ['zigbee'],
    queryFn: () => lireRoute<CarteZigbee>(jeton, '/supervision/zigbee'),
    // Seulement quand le hub a accepté l'accès.
    enabled: actif && !!lecture.data,
    retry: false,
    refetchInterval: 30000,
  });

  const lu = !!lecture.data;

  // Profil et version : à l'ouverture et à chaque retour en ligne.
  useEffect(() => {
    if (!actif || injoignable || !lu) return;
    void (async () => {
      const [profil, hub] = await Promise.all([
        appeler<{ couleur?: Couleur }>(HUB, jeton, '/profil'),
        appeler<{ version?: string }>(HUB, jeton, '/hub'),
      ]);
      if (profil?.statut === 200) {
        const recue = profil.corps.couleur === 'bleu' ? 'bleu' : 'jaune';
        setCouleur(recue);
        stockage.garder('couleur', recue);
        await suivreLaCouleur(recue);
      }
      if (hub?.statut === 200) setVersionHub(hub.corps.version);
    })();
  }, [actif, injoignable, lu, jeton]);

  /** L'accès n'est gardé qu'après une lecture réussie du hub (E06 AD-5). */
  const relier = useCallback(
    async (nouveau: string) => {
      setReseauInterdit(!(await accesReseauLocal()));
      const r = await appeler(HUB, nouveau, '/statuts');
      if (r?.statut !== 200) return false;
      await stockage.garderJeton(nouveau);
      setEchecs(0);
      setJeton(nouveau);
      setAcces('ok');
      return true;
    },
    [],
  );

  const relire = useCallback(() => {
    void client.invalidateQueries();
  }, [client]);

  /** Une écriture : attente affichée, lectures en cours écartées, puis relecture. */
  const ecrire = useCallback(
    async <T,>(id: string, chemin: string, methode: 'POST' | 'PUT', corps: unknown, delai: number): Promise<Reponse<T> | null> => {
      if (enCours.current.has(id) || injoignable) return null;
      enCours.current.add(id);
      setAttente(new Set(enCours.current));
      setMessage(null);
      const debut = Date.now();
      // Une lecture partie avant la commande ne doit pas réafficher l'ancien état.
      await client.cancelQueries({ queryKey: ['maison'] });
      const r = await appeler<T>(HUB, jeton, chemin, { methode, corps, delai });
      if (r?.statut === 401) {
        await perdreAcces();
      } else {
        if (!r) setMessage(PHRASE_PERDUE);
        else if (r.statut >= 300) setMessage(phraseDeRefus(r.statut, r.corps.motif));
        await client.cancelQueries({ queryKey: ['maison'] });
        await client.invalidateQueries({ queryKey: ['maison'] });
        if (r?.statut === 200 && methode === 'POST') {
          // Délai entre l'appui et l'état confirmé affiché (E06-REQ-18).
          requestAnimationFrame(() =>
            setDelais((d) => {
              const suite = [...d, Date.now() - debut].slice(-100);
              stockage.garder('delais', suite);
              return suite;
            }),
          );
        }
      }
      enCours.current.delete(id);
      setAttente(new Set(enCours.current));
      return r;
    },
    [client, jeton, injoignable, perdreAcces],
  );

  const commander = useCallback(
    async (e: Equipement, capacite: Capacite, valeur: boolean | number) => {
      await ecrire(e.id, `/equipements/${e.id}/commandes`, 'POST', { capacite, valeur }, DELAI_COMMANDE);
    },
    [ecrire],
  );

  const commanderGroupe = useCallback(
    async (g: Groupe, capacite: Capacite, valeur: boolean | number) => {
      const r = await ecrire<ResultatGroupe>(g.id, `/groupes/${g.id}/commandes`, 'POST', { capacite, valeur }, DELAI_COMMANDE);
      if (r?.statut !== 207) return;
      const rates = r.corps.resultats.filter((x) => x.resultat !== 'succes' && x.motif !== 'coupee_au_mur');
      const noms = rates.map((x) => maison?.equipements.find((e) => e.id === x.equipementId)?.nom ?? '?').join(', ');
      const quoi = g.famille === 'volets' ? 'volets' : 'équipements';
      setMessage(`${rates.length} ${quoi} sur ${r.corps.resultats.length} n'ont pas suivi : ${noms}`);
    },
    [ecrire, maison],
  );

  const regler = useCallback(
    async (cle: 'mode' | 'ete', valeur: string) => {
      await ecrire(cle, `/statuts/${cle}`, 'PUT', { valeur }, 3000);
    },
    [ecrire],
  );

  const lireResolues = useCallback(
    async () => (await lireRoute<{ alertes: Alerte[] }>(jeton, '/alertes?etat=resolue')).alertes,
    [jeton, lireRoute],
  );

  const zigbeeLu = zigbee.data;
  const valeur = useMemo<Valeur>(
    () => ({
      acces, actif, reseauInterdit, maison, carte: zigbeeLu, injoignable, couleur, versionHub, dureeMs,
      attente, message, delais, relier, commander, commanderGroupe, regler, lireResolues, relire,
    }),
    [
      acces, actif, reseauInterdit, maison, zigbeeLu, injoignable, couleur, versionHub, dureeMs,
      attente, message, delais, relier, commander, commanderGroupe, regler, lireResolues, relire,
    ],
  );

  return <Contexte.Provider value={valeur}>{children}</Contexte.Provider>;
}
