// L'état de la maison vu par l'application : lectures périodiques (E06 AD-3),
// commandes confirmées par le hub (AD-4), accès du téléphone (AD-5) et choix
// du chemin, par le Wi-Fi ou par AWS (AD-15).
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { AppState, Platform } from 'react-native';
import {
  appeler, DELAI_COMMANDE, DELAI_COMMANDE_DISTANTE, DELAI_LECTURE_DISTANTE, type Options, type Reponse,
} from '../api/client';
import {
  aDemander, appareilDeJeton, echecDAppairage, echecDAssociation, estTelephone, nomDeModele, PHRASE_CERTIFICAT, PHRASE_HORS_WIFI, PHRASE_SANS_AUTORITE,
} from '../domaine/appairage';
import { attendUnGeste, causeDe, choisirVoie, INACTIVITE, rythme, type Cause, type Distant, type Voie } from '../domaine/acces';
import { reunirOuvertures } from '../domaine/alertes';
import { echecDEchange } from '../domaine/invites';
import type { ListeScenarios } from '../domaine/scenarios';
import { lireRole, type Role, suffit } from '../domaine/role';
import { PHRASE_PERDUE, phraseDeRefus, PHRASES_CAUSE } from '../domaine/refus';
import type { Alerte, Capacite, CarteZigbee, Couleur, EntreeJournal, Equipement, Groupe, Maison, MaisonRecue, MesureTechnique, ResultatGroupe, Configuration } from '../domaine/types';
import * as connexion from './connexion';
import { chargerDistant } from './distant';
import { suivreLaCouleur } from './icone';
import { invitationDePage } from './navigateur';
import { accesReseauLocal, baseDe, HUB, HUB_HTTPS, hubReconnu } from './reseau';
import * as stockage from './stockage';

type Acces = 'chargement' | 'aucun' | 'refuse' | 'ok';

export interface Valeur {
  acces: Acces;
  actif: boolean;
  reseauInterdit: boolean;
  maison: Maison | null;
  coupees: ReadonlySet<string>;
  injoignable: boolean;
  /** L'état affiché est le dernier connu ; sa relecture est en cours (E06-REQ-117). */
  miseAJour: boolean;
  voie: Voie | null;
  /** Pourquoi la maison ne répond pas, quand on le sait. */
  cause: Cause | null;
  /** L'accès distant est réglé dans cette version. */
  distantPossible: boolean;
  accesMaison: boolean;
  google: boolean;
  /** Adresse du compte Google connecté, si elle est connue. */
  courriel: string | null;
  erreurGoogle: string | null;
  /** Fin de l'accès, pour un invité relié par un QR code (E07). */
  finInvite: string | null;
  /** QR code scanné, pas encore échangé : « remplace » s'il faut d'abord
   *  accepter de perdre l'accès de ce navigateur (E07 AD-2). */
  invitation: { remplace: boolean } | null;
  erreurInvite: string | null;
  accepterInvitation: () => Promise<void>;
  refuserInvitation: () => void;
  quitterInvite: () => Promise<void>;
  couleur: Couleur;
  /** Rôle appliqué par le hub ; null tant qu'il n'est pas lu (E06 AD-65). */
  role: Role | null;
  /** Alias du profil connecté ; vide tant qu'il n'est pas lu, ou sans profil. */
  alias: string;
  versionHub?: string;
  dureeMs?: number;
  attente: ReadonlySet<string>;
  message: string | null;
  delais: number[];
  relier: (jeton: string) => Promise<boolean>;
  /** Cette version sait appairer : elle connaît l'autorité de la maison. */
  appairable: boolean;
  /** L'accès à la maison est celui d'un téléphone appairé. */
  appaire: boolean;
  /** Identifiant au registre, repris pour les notifications (E05 AD-60). */
  appareilId: string | null;
  /** Échange un code d'appairage ; rend la phrase d'un échec, sinon null. */
  appairer: (code: string) => Promise<string | null>;
  /** Juste après un appairage : associer un compte Google ? (E06-REQ-37) */
  proposerGoogle: boolean;
  plusTard: () => void;
  /** Associe un compte Google à la personne du téléphone ; phrase d'un échec. */
  associerGoogle: () => Promise<string | null>;
  commander: (e: Equipement, capacite: Capacite, valeur: boolean | number) => Promise<void>;
  commanderGroupe: (g: Groupe, capacite: Capacite, valeur: boolean | number) => Promise<void>;
  regler: (cle: 'mode' | 'ete', valeur: string) => Promise<void>;
  /** Arrête les rappels d'une ouverture oubliée (E06 AD-56). */
  laisserOuvert: (a: Alerte) => Promise<void>;
  lireResolues: () => Promise<Alerte[]>;
  lireMesures: () => Promise<MesureTechnique[]>;
  /** Dernières lignes du journal du hub, la plus récente d'abord (E06 AD-74). */
  lireJournal: () => Promise<EntreeJournal[]>;
  /** Les trois lectures des vues techniques (E06 AD-27). */
  lireCarte: () => Promise<CarteZigbee>;
  lireConfiguration: () => Promise<Configuration>;
  /** Statut de la demande de relevé : 202 si le hub l'a prise. */
  demanderMaillage: () => Promise<number>;
  lireScenarios: () => Promise<ListeScenarios>;
  choisirEtat: (id: string, valeur: 'actif' | 'inactif') => Promise<void>;
  /** Délai avant la lecture suivante des scénarios (E06 AD-34). */
  periodeScenarios: () => number;
  relire: () => void;
  /** Une requête par le chemin choisi. */
  requete: <T>(chemin: string, options?: Options) => Promise<Reponse<T> | null>;
  /** Délai avant la lecture suivante. */
  periode: () => number;
  /** Un geste de la personne : l'écran n'est pas oublié. */
  geste: () => void;
  connecterGoogle: () => Promise<void>;
  deconnecterGoogle: () => Promise<void>;
}

const ERREURS_GOOGLE: Record<connexion.Resultat, string | null> = {
  ok: null,
  annulee: null,
  compte_inconnu: PHRASES_CAUSE.compte_inconnu,
  echec: "La connexion n'a pas abouti. Réessayez.",
};
/** Le compte connecté et le téléphone désignent-ils la même personne ? */
async function memePersonne(d: Distant, acces: string, jeton: string): Promise<boolean> {
  const ici = await appeler<{ alias?: string }>(HUB_HTTPS, jeton, '/profil');
  const dehors = await appeler<{ alias?: string }>(d.api, acces, '/profil', { delai: DELAI_LECTURE_DISTANTE });
  return ici?.statut === 200 && dehors?.statut === 200 && !!ici.corps.alias && ici.corps.alias === dehors.corps.alias;
}

/** Avant ce délai, l'indicateur de mise à jour ne ferait que clignoter. */
const DELAI_MISE_A_JOUR = 300;

const PASS_TERMINE = 'Votre accès invité est terminé.';
const CONNEXION_PERDUE = 'Votre connexion Google a expiré. Connectez-vous à nouveau.';

/** Requête qui n'a pas quitté l'application (statut 0). */
const jamaisPartie = <T,>(motif: Cause) => ({ statut: 0, corps: { motif } }) as Reponse<T>;

const Contexte = createContext<Valeur | null>(null);

export function useMaison(): Valeur {
  const v = useContext(Contexte);
  if (!v) throw new Error('hors de la maison');
  return v;
}

export function FournisseurMaison({ children }: Readonly<{ children: ReactNode }>) {
  const client = useQueryClient();
  const [pret, setPret] = useState(false);
  const [refuse, setRefuse] = useState(false);
  const [distant, setDistant] = useState<Distant | null>(null);
  const [google, setGoogle] = useState(false);
  const [courriel, setCourriel] = useState<string | null>(null);
  useEffect(() => {
    void stockage.lireSecret('courriel').then((v) => setCourriel(google ? v : null));
  }, [google]);
  const [erreurGoogle, setErreurGoogle] = useState<string | null>(null);
  const [pass, setPass] = useState('');
  const [finInvite, setFinInvite] = useState<string | null>(null);
  const [invitation, setInvitation] = useState<{ code: string; remplace: boolean } | null>(null);
  const [erreurInvite, setErreurInvite] = useState<string | null>(null);
  const [voie, setVoie] = useState<Voie | null>(null);
  const [cause, setCause] = useState<Cause | null>(null);
  const [jeton, setJeton] = useState('');
  const [proposerGoogle, setProposerGoogle] = useState(false);
  const renouvellement = useRef(false);
  const [reseauInterdit, setReseauInterdit] = useState(false);
  const [cache, setCache] = useState<Maison | null>(null);
  const [couleur, setCouleur] = useState<Couleur>('jaune');
  const [role, setRole] = useState<Role | null>(null);
  const [alias, setAlias] = useState('');
  const [versionHub, setVersionHub] = useState<string>();
  const [dureeMs, setDureeMs] = useState<number>();
  const [echecs, setEchecs] = useState(0);
  const [auPremierPlan, setAuPremierPlan] = useState(true);
  const [attente, setAttente] = useState<ReadonlySet<string>>(new Set());
  const [message, setMessage] = useState<string | null>(null);
  const [delais, setDelais] = useState<number[]>([]);
  const enCours = useRef(new Set<string>());
  const dernierGeste = useRef(Date.now());
  const sonde = useRef(0);

  let acces: Acces = refuse ? 'refuse' : 'aucun';
  if (!pret) acces = 'chargement';
  else if (invitation) acces = 'aucun';
  else if (jeton || google || pass) acces = 'ok';

  const oublierRole = useCallback(() => {
    setRole(null);
    setAlias('');
    stockage.effacer('role');
  }, []);

  /** Plus rien de la maison ne reste dans ce navigateur. */
  const oublierMaison = useCallback(() => {
    setCache(null);
    oublierRole();
    client.clear();
    stockage.effacer('maison');
  }, [client, oublierRole]);

  /** Fin de l'accès d'un invité : retiré, terminé, ou quitté. */
  const perdrePass = useCallback(async (raison: string | null) => {
    setPass('');
    setFinInvite(null);
    setErreurInvite(raison);
    oublierMaison();
    stockage.effacer('finInvite');
    await stockage.effacerSecret('invite');
  }, [oublierMaison]);

  /** Échange le code du QR code contre un pass (E07 AD-2), qui remplace tout
   *  autre accès de ce navigateur. */
  const echanger = useCallback(async (d: Distant, code: string) => {
    setErreurInvite(null);
    const r = await appeler<{ pass: string; finLe: string }>(`${d.api}/invite`, '', '/invites/echange',
      { methode: 'POST', corps: { code }, delai: DELAI_COMMANDE_DISTANTE });
    if (r?.statut !== 200) {
      const { phrase, encore } = echecDEchange(r);
      setErreurInvite(phrase);
      setInvitation(encore ? { code, remplace: false } : null);
      return;
    }
    oublierMaison();
    await stockage.garderSecret('invite', r.corps.pass);
    stockage.garder('finInvite', r.corps.finLe);
    await stockage.effacerSecret('jeton');
    await connexion.oublier(d);
    setJeton('');
    setGoogle(false);
    setErreurGoogle(null);
    setRefuse(false);
    setCause(null);
    setPass(r.corps.pass);
    setFinInvite(r.corps.finLe);
    setInvitation(null);
  }, [oublierMaison]);

  useEffect(() => {
    void (async () => {
      setCache(await stockage.lire<Maison>('maison'));
      setCouleur((await stockage.lire<Couleur>('couleur')) ?? 'jaune');
      setRole(lireRole(await stockage.lire('role')));
      setDelais((await stockage.lire<number[]>('delais')) ?? []);
      setReseauInterdit(!(await accesReseauLocal()));
      const jetonGarde = (await stockage.lireSecret('jeton')) ?? '';
      setJeton(jetonGarde);
      const code = invitationDePage();
      const d = await chargerDistant();
      setDistant(d);
      if (d) {
        const retour = await connexion.reprendre(d);
        if (retour) setErreurGoogle(ERREURS_GOOGLE[retour]);
        // Un compte remplace le pass d'un invité.
        if (retour === 'ok') await perdrePass(null);
        const googleGarde = !!(await stockage.lireSecret('google'));
        const passGarde = (await stockage.lireSecret('invite')) ?? '';
        setGoogle(googleGarde);
        setPass(passGarde);
        setFinInvite(await stockage.lire<string>('finInvite'));
        if (code) {
          const remplace = !!jetonGarde || googleGarde || !!passGarde;
          setInvitation({ code, remplace });
          if (!remplace) await echanger(d, code);
        }
      }
      setPret(true);
    })();
    const abonnement = AppState.addEventListener('change', (s) => setAuPremierPlan(s === 'active'));
    return () => abonnement.remove();
    // Une seule fois, à l'ouverture.
  }, [echanger, perdrePass]);

  useEffect(() => {
    if (!message) return;
    const t = setTimeout(() => setMessage(null), 6000);
    return () => clearTimeout(t);
  }, [message]);

  /** Après un 401 : plus aucune requête avant un nouveau code (E06-REQ-14). */
  const perdreAcces = useCallback(async () => {
    setRefuse(true);
    setJeton('');
    setProposerGoogle(false);
    oublierRole();
    await client.cancelQueries();
    client.clear();
    stockage.effacer('renouvellement');
    await stockage.effacerSecret('jeton');
  }, [client, oublierRole]);

  /** Choisit le chemin : la maison si elle répond, sinon AWS (AD-15). */
  const sonder = useCallback(async () => {
    const numero = ++sonde.current;
    // Le hub est cherché là où le jeton partira : en HTTPS pour un téléphone.
    const base = jeton ? baseDe(jeton) : null;
    const reconnu = base !== null && (await hubReconnu(!!distant, base));
    // Seule la dernière demande compte.
    if (numero === sonde.current) setVoie(choisirVoie({ hubReconnu: reconnu, jeton: !!jeton, google: google || !!pass }));
  }, [jeton, distant, google, pass]);

  // Un nouveau chemin repart sans les échecs de l'ancien.
  useEffect(() => {
    setEchecs(0);
    setCause(null);
  }, [voie]);

  /** Une requête par le chemin choisi. Jamais renvoyée par l'autre. */
  const requete = useCallback(
    async <T,>(chemin: string, options: Options = {}): Promise<Reponse<T> | null> => {
      if (voie === 'locale') {
        const base = baseDe(jeton);
        if (base === null) return jamaisPartie('sans_reseau');
        const r = await appeler<T>(base, jeton, chemin, options);
        if (r?.statut === 401) await perdreAcces();
        return r;
      }
      if (voie !== 'distante' || !distant) return jamaisPartie('sans_reseau');
      // Une lecture plus lente que les autres garde son délai (E06 AD-86).
      const delai = options.methode ? DELAI_COMMANDE_DISTANTE : Math.max(options.delai ?? 0, DELAI_LECTURE_DISTANTE);
      if (pass) {
        const r = await appeler<T>(`${distant.api}/invite`, pass, chemin, { ...options, delai });
        if (r?.statut === 401) await perdrePass(PASS_TERMINE);
        return r;
      }
      const acces = await connexion.jetonAcces(distant);
      if (acces.motif === 'google_requis') {
        setGoogle(false);
        setErreurGoogle(CONNEXION_PERDUE);
      }
      if (acces.motif) return jamaisPartie(acces.motif);
      const r = await appeler<T>(distant.api, acces.jeton, chemin, { ...options, delai });
      if (r?.statut === 401) connexion.oublierAcces();
      return r;
    },
    [voie, distant, jeton, pass, perdreAcces, perdrePass],
  );

  const lireRoute = useCallback(
    async <T,>(chemin: string): Promise<T> => {
      const r = await requete<T>(chemin);
      if (r?.statut !== 200) throw new Error(chemin);
      return r.corps;
    },
    [requete],
  );

  const lireCarte = useCallback(() => lireRoute<CarteZigbee>('/supervision/zigbee'), [lireRoute]);

  const actif = acces === 'ok' && auPremierPlan;

  // En quittant l'écran, le chemin est oublié : au retour, aucun jeton ne part
  // avant d'avoir reconnu le hub.
  useEffect(() => {
    if (actif) return void sonder();
    sonde.current++;
    setVoie(null);
  }, [actif, sonder]);

  // La maison est cherchée de temps en temps tant qu'on passe par AWS.
  useEffect(() => {
    if (!actif || !jeton || voie === 'locale') return;
    const t = setInterval(() => void sonder(), voie === 'distante' ? 30_000 : 5000);
    return () => clearInterval(t);
  }, [actif, jeton, voie, sonder]);

  // Deux lectures locales sans réponse : la maison est peut-être hors de portée.
  useEffect(() => {
    if (actif && voie === 'locale' && echecs >= 2) void sonder();
  }, [actif, voie, echecs, sonder]);

  /** Une seule requête sur les deux voies : après un 401, une seule ligne au
   *  journal du hub (E06-REQ-14). À distance, la cause d'un échec est gardée. */
  const lireMaison = useCallback(async (signal: AbortSignal): Promise<Omit<Maison, 'luLe'>> => {
    let delaiDepasse = false;
    const r = await requete<MaisonRecue>('/maison', { surEchec: (d) => { delaiDepasse = d; } });
    signal.throwIfAborted();
    if (r?.statut !== 200) {
      if (voie === 'distante') setCause(causeDe(r, delaiDepasse));
      throw new Error('/maison');
    }
    setCause(null);
    setVersionHub(r.corps.version);
    const { pieces, equipements, groupes, statuts, alertes } = r.corps;
    return { pieces, equipements, groupes, statuts, alertes: reunirOuvertures(alertes, equipements), coupeesAuMur: r.corps.coupeesAuMur ?? [],
      techniqueADistance: r.corps.techniqueADistance === true };
  }, [requete, voie]);

  /** « signal » : lecture écartée par une commande, un changement de chemin ou
   *  une déconnexion ; elle ne change alors plus rien. */
  const lireTout = useCallback(async (signal: AbortSignal): Promise<Maison> => {
    const debut = Date.now();
    try {
      const maison: Maison = { ...(await lireMaison(signal)), luLe: new Date().toISOString() };
      signal.throwIfAborted();
      setEchecs(0);
      setDureeMs(Date.now() - debut);
      setCache(maison);
      stockage.garder('maison', maison);
      return maison;
    } catch (error_) {
      if (!signal.aborted) setEchecs((n) => n + 1);
      throw error_;
    }
  }, [lireMaison]);

  const lisible = actif && (voie === 'locale' || voie === 'distante') && !attendUnGeste(cause);
  const lecture = useQuery({
    queryKey: ['maison', voie],
    queryFn: ({ signal }) => lireTout(signal),
    // Au retour sur un chemin, son ancienne réponse ne sert plus.
    gcTime: 0,
    enabled: lisible,
    retry: false,
    // Plus souvent pendant un mouvement de volet ou une consigne à confirmer.
    refetchInterval: (q) =>
      rythme(voie, !!q.state.data?.equipements.some((e) => e.mouvement || e.demande), Date.now() - dernierGeste.current),
  });
  const maison = cache;
  const lu = !!lecture.data;
  const injoignable =
    acces === 'ok' && (voie === 'aucune' || attendUnGeste(cause) || echecs >= 2 || (echecs === 1 && !lu));

  // À l'ouverture, au retour dans l'application et au changement de chemin :
  // rien n'a encore été relu. Une relecture rapide n'est pas signalée.
  const perimee = actif && !!maison && !lu && !injoignable;
  const [miseAJour, setMiseAJour] = useState(false);
  useEffect(() => {
    if (!perimee) return setMiseAJour(false);
    const t = setTimeout(() => setMiseAJour(true), DELAI_MISE_A_JOUR);
    return () => clearTimeout(t);
  }, [perimee]);

  // Profil : à l'ouverture et à chaque retour en ligne.
  useEffect(() => {
    if (!lisible || injoignable || !lu) return;
    void (async () => {
      const profil = await requete<{ alias?: string; couleur?: Couleur; role?: string }>('/profil');
      if (profil?.statut === 200) {
        const lue = lireRole(profil.corps.role);
        setRole(lue);
        setAlias(profil.corps.alias ?? '');
        stockage.garder('role', lue);
        const recue = profil.corps.couleur === 'bleu' ? 'bleu' : 'jaune';
        setCouleur(recue);
        stockage.garder('couleur', recue);
        await suivreLaCouleur(recue);
      }
    })();
  }, [lisible, injoignable, lu, voie, requete]);

  // Un appareil connecté à Google dit son adresse au hub, qui l'affiche à
  // l'administrateur (E05 AD-83). Ni un invité ni la tablette, partagée.
  useEffect(() => {
    if (!lisible || injoignable || !lu || !courriel || !suffit(role, 'utilisateur') || alias === 'tablette') return;
    void requete('/profil/courriel', { methode: 'PUT', corps: { courriel } });
  }, [lisible, injoignable, lu, voie, role, alias, courriel, requete]);

  const garderAcces = useCallback(
    async (nouveau: string) => {
      await stockage.garderSecret('jeton', nouveau);
      stockage.effacer('renouvellement');
      setEchecs(0);
      setRefuse(false);
      oublierRole();
      setJeton(nouveau);
    },
    [oublierRole],
  );

  /** L'accès n'est gardé qu'après une lecture réussie du hub (E06 AD-5). */
  const relier = useCallback(
    async (nouveau: string) => {
      setReseauInterdit(!(await accesReseauLocal()));
      const base = baseDe(nouveau);
      if (base === null || !(await hubReconnu(!!distant, base))) return false;
      const r = await appeler(base, nouveau, '/statuts');
      if (r?.statut !== 200) return false;
      await garderAcces(nouveau);
      return true;
    },
    [distant, garderAcces],
  );

  /** Le code s'échange sur le Wi-Fi, en HTTPS (E05 AD-50). Sans l'autorité,
   *  rien n'est envoyé. */
  const appairer = useCallback(
    async (code: string) => {
      if (!HUB_HTTPS) return PHRASE_SANS_AUTORITE;
      setReseauInterdit(!(await accesReseauLocal()));
      if (!(await hubReconnu(!!distant, HUB_HTTPS))) {
        // Le hub répond en HTTP mais pas en HTTPS : c'est son certificat.
        return (await hubReconnu(!!distant, HUB)) ? PHRASE_CERTIFICAT : PHRASE_HORS_WIFI;
      }
      const nom = nomDeModele((Platform.constants as { Model?: unknown }).Model);
      const r = await appeler<{ jeton: string }>(HUB_HTTPS, '', '/appareils/echange',
        { methode: 'POST', corps: { code, ...(nom && { nom }) }, delai: DELAI_COMMANDE });
      if (r?.statut !== 200) return echecDAppairage(r);
      await garderAcces(r.corps.jeton);
      setProposerGoogle(!!distant && !google);
      return null;
    },
    [distant, google, garderAcces],
  );

  const plusTard = useCallback(() => setProposerGoogle(false), []);

  /** Ticket du hub sur le Wi-Fi, connexion Google, ticket présenté par AWS
   *  (E05 AD-55). En échec, l'accès à la maison reste. */
  const associerGoogle = useCallback(async () => {
    if (!distant || !HUB_HTTPS || !estTelephone(jeton)) return PHRASE_SANS_AUTORITE;
    const t = await appeler<{ ticket: string }>(HUB_HTTPS, jeton, '/appareils/moi/association', { methode: 'POST', corps: {} });
    if (t?.statut === 401) await perdreAcces();
    if (!t) return PHRASE_HORS_WIFI;
    if (t.statut !== 201) return echecDAssociation(t);
    setErreurGoogle(null);
    const connecte = !google;
    if (connecte) {
      const resultat = await connexion.connecter(distant);
      if (resultat !== 'ok') return ERREURS_GOOGLE[resultat] ?? '';
    }
    const acces = await connexion.jetonAcces(distant);
    const r = acces.motif
      ? null
      : await appeler(distant.api, acces.jeton, '/comptes/association',
        { methode: 'POST', corps: { ticket: t.corps.ticket }, delai: DELAI_COMMANDE_DISTANTE });
    if (r?.statut !== 201) {
      // Compte déjà rattaché : gardé s'il est celui de la personne du
      // téléphone, pour qu'elle soit la même à la maison et dehors (E05 AD-55).
      const meme = r?.corps.motif === 'compte_deja_rattache' && !acces.motif && await memePersonne(distant, acces.jeton, jeton);
      if (!meme) {
        if (connecte) await connexion.oublier(distant);
        return echecDAssociation(r);
      }
    }
    // Le jeton suivant porte le groupe où AWS vient d'admettre le compte.
    connexion.oublierAcces();
    setCause(null);
    setGoogle(true);
    setProposerGoogle(false);
    return null;
  }, [distant, jeton, google, perdreAcces]);

  // Le jeton d'un téléphone se renouvelle à l'ouverture, une fois par jour au
  // plus, sur le Wi-Fi ; le hub décide (E05 AD-52).
  useEffect(() => {
    if (!actif || voie !== 'locale' || !estTelephone(jeton) || renouvellement.current) return;
    renouvellement.current = true;
    void (async () => {
      if (aDemander(await stockage.lire<number>('renouvellement'), Date.now())) {
        const r = await requete<{ jeton: string }>('/appareils/moi/jeton', { methode: 'POST', corps: {} });
        if (r?.statut === 200) {
          await stockage.garderSecret('jeton', r.corps.jeton);
          setJeton(r.corps.jeton);
        }
        if (r?.statut === 200 || r?.statut === 204) stockage.garder('renouvellement', Date.now());
      }
      renouvellement.current = false;
    })();
  }, [actif, voie, jeton, requete]);

  const relire = useCallback(() => {
    setCause(null);
    void sonder();
    void client.invalidateQueries();
  }, [client, sonder]);

  const geste = useCallback(() => {
    const oublie = Date.now() - dernierGeste.current >= INACTIVITE;
    dernierGeste.current = Date.now();
    if (oublie) void client.invalidateQueries({ queryKey: ['maison'] });
  }, [client]);

  const periode = useCallback(() => rythme(voie, false, Date.now() - dernierGeste.current), [voie]);

  const connecterGoogle = useCallback(async () => {
    if (!distant) return;
    setErreurGoogle(null);
    const r = await connexion.connecter(distant);
    setErreurGoogle(ERREURS_GOOGLE[r]);
    if (r !== 'ok') return;
    setCause(null);
    setGoogle(true);
  }, [distant]);

  const accepterInvitation = useCallback(async () => {
    if (distant && invitation) await echanger(distant, invitation.code);
  }, [distant, invitation, echanger]);

  const refuserInvitation = useCallback(() => {
    setInvitation(null);
    setErreurInvite(null);
  }, []);

  const quitterInvite = useCallback(() => perdrePass(null), [perdrePass]);

  /** L'accès à la maison, lui, reste. */
  const deconnecterGoogle = useCallback(async () => {
    if (!distant) return;
    setGoogle(false);
    if (!jeton) oublierMaison();
    await connexion.deconnecter(distant);
  }, [distant, jeton, oublierMaison]);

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
      const r = await requete<T>(chemin, { methode, corps, delai });
      // Un accès local refusé est déjà effacé : plus rien à relire.
      if (r?.statut !== 401 || voie === 'distante') {
        if (!r) setMessage(PHRASE_PERDUE);
        else if (r.statut === 0 || r.statut >= 300) setMessage(phraseDeRefus(r.statut, r.corps.motif));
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
    [client, injoignable, requete, voie],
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

  const laisserOuvert = useCallback(
    async (a: Alerte) => {
      await ecrire(a.id, `/alertes/${a.id}/rappels`, 'PUT', { valeur: 'arretes' }, 3000);
    },
    [ecrire],
  );

  const lireResolues = useCallback(
    async () => (await lireRoute<{ alertes: Alerte[] }>('/alertes?etat=resolue')).alertes,
    [lireRoute],
  );

  const lireMesures = useCallback(
    async () => (await lireRoute<{ mesures: MesureTechnique[] }>('/mesures-techniques')).mesures,
    [lireRoute],
  );

  const lireJournal = useCallback(
    async () => (await lireRoute<{ entrees: EntreeJournal[] }>('/journal?limite=100')).entrees,
    [lireRoute],
  );

  const lireConfiguration = useCallback(() => lireRoute<Configuration>('/configuration'), [lireRoute]);
  const demanderMaillage = useCallback(
    async () => (await requete('/supervision/zigbee/maillage', { methode: 'POST' }))?.statut ?? 0,
    [requete],
  );

  const lireScenarios = useCallback(() => lireRoute<ListeScenarios>('/scenarios'), [lireRoute]);

  const choisirEtat = useCallback(
    async (id: string, valeur: 'actif' | 'inactif') => {
      await client.cancelQueries({ queryKey: ['scenarios'] });
      await ecrire(id, `/scenarios/${id}/etat`, 'PUT', { valeur }, 3000);
      // Confirmé ou non, l'état affiché est celui que le hub relit.
      await client.invalidateQueries({ queryKey: ['scenarios'] });
    },
    [client, ecrire],
  );

  const periodeScenarios = useCallback(
    () => (voie === 'distante' && Date.now() - dernierGeste.current >= INACTIVITE ? 60_000 : 30_000),
    [voie],
  );

  const coupees = useMemo(() => new Set(maison?.coupeesAuMur), [maison]);
  const motif = voie === 'aucune' && distant && !google && !pass ? 'google_requis' : cause;
  const valeur = useMemo<Valeur>(
    () => ({
      acces, actif, reseauInterdit, maison, coupees, injoignable, miseAJour, voie, cause: motif, distantPossible: !!distant, accesMaison: !!jeton,
      google, courriel, erreurGoogle, finInvite, invitation, erreurInvite, accepterInvitation, refuserInvitation, quitterInvite, couleur, role, alias, versionHub, dureeMs, attente, message, delais, relier, appairable: !!HUB_HTTPS, appaire: estTelephone(jeton), appareilId: appareilDeJeton(jeton), appairer, proposerGoogle, plusTard, associerGoogle, commander, commanderGroupe,
      regler, laisserOuvert, lireResolues, lireMesures, lireJournal, lireCarte, lireConfiguration, demanderMaillage, lireScenarios, choisirEtat, periodeScenarios, relire, requete, periode, geste, connecterGoogle, deconnecterGoogle,
    }),
    [
      acces, actif, reseauInterdit, maison, coupees, injoignable, miseAJour, voie, motif, distant, jeton,
      google, courriel, erreurGoogle, finInvite, invitation, erreurInvite, accepterInvitation, refuserInvitation, quitterInvite, couleur, role, alias, versionHub, dureeMs, attente, message, delais, relier, appairer, proposerGoogle, plusTard, associerGoogle, commander, commanderGroupe,
      regler, laisserOuvert, lireResolues, lireMesures, lireJournal, lireCarte, lireConfiguration, demanderMaillage, lireScenarios, choisirEtat, periodeScenarios, relire, requete, periode, geste, connecterGoogle, deconnecterGoogle,
    ],
  );

  return <Contexte.Provider value={valeur}>{children}</Contexte.Provider>;
}
