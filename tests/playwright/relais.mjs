// Sert la version web de l'application, pour les parcours de test seulement
// (E06 AD-8) :
// - port 4173 : comme à la maison, « /api » est relayé vers le hub ;
// - port 4174 : comme en ligne, avec un faux Cognito et une fausse API
//   distante, qui passe par le faux AWS IoT Core (« nestor-ia-sim aws ») comme
//   la vraie : mêmes messages, même traitement par le hub (E05 AD-19).
import { createHash, randomUUID } from 'node:crypto';
import { createReadStream, existsSync, readFileSync, statSync } from 'node:fs';
import { createServer, request } from 'node:http';
import { extname, join, normalize } from 'node:path';
import { page } from '../../composants/app/outils/preparer-web.mjs';

const site = join(import.meta.dirname, '../../composants/app/dist');
const hub = new URL(process.env.NESTOR_IA_URL ?? 'http://localhost:8080');
const types = { '.html': 'text/html', '.js': 'text/javascript', '.json': 'application/json', '.png': 'image/png', '.ttf': 'font/ttf', '.ico': 'image/x-icon' };

function relayer(req, res, headers) {
  const amont = request({ hostname: hub.hostname, port: hub.port, path: req.url, method: req.method, headers }, (r) => {
    res.writeHead(r.statusCode, r.headers);
    r.pipe(res);
  });
  amont.on('error', () => res.destroy());
  req.pipe(amont);
}

/** Fichier du site ; une adresse d'écran rend la page de l'application. */
function fichier(req) {
  const chemin = join(site, normalize(decodeURIComponent(new URL(req.url, 'http://x').pathname)));
  return chemin.startsWith(site) && existsSync(chemin) && statSync(chemin).isFile() ? chemin : join(site, 'index.html');
}
const typeDe = (f) => types[extname(f)] ?? 'application/octet-stream';

createServer((req, res) => {
  if (req.url.startsWith('/api/')) return relayer(req, res, req.headers);
  const f = fichier(req);
  res.writeHead(200, { 'Content-Type': typeDe(f) });
  createReadStream(f).pipe(res);
}).listen(Number(process.env.NESTOR_IA_RELAIS_PORT ?? 4173));

// --- En ligne ---------------------------------------------------------------

const port = Number(process.env.NESTOR_IA_RELAIS_DISTANT_PORT ?? 4174);
const origine = `http://localhost:${port}`;
const distant = { api: origine, connexion: `${origine}/cognito`, client: 'clientdetest' };
const aws = process.env.NESTOR_IA_SIM_AWS_URL ?? 'http://localhost:9104';
// Un profil de tests/config/profils.yaml, ou celui que le parcours demande ;
// comme la vraie API distante, le rôle envoyé est toujours « admin » (E06 AD-62).
const auteurDe = (req) => ({ sujet: req.headers['x-sujet'] ?? 'admin-e2e', role: 'admin' });

// La vraie règle de sécurité du site, lue dans le modèle AWS.
const modele = readFileSync(join(import.meta.dirname, '../../deploy/aws/distant.yaml'), 'utf8');
const regle = /ContentSecurityPolicy: >-\n((?: {14}.*\n)+)/.exec(modele)[1].trim().replaceAll(/\s+/g, ' ');

const codes = new Map(); // code → empreinte PKCE
const acces = new Set();
const renouvellements = new Set();

const json = (res, statut, corps) => {
  res.writeHead(statut, { 'Content-Type': statut < 400 ? 'application/json' : 'application/problem+json' });
  res.end(JSON.stringify(corps));
};
const rediriger = (res, adresse) => {
  res.writeHead(302, { Location: adresse });
  res.end();
};

async function cognito(req, res, url) {
  const q = url.searchParams;
  if (url.pathname === '/cognito/oauth2/authorize') {
    const code = randomUUID();
    codes.set(code, q.get('code_challenge'));
    return rediriger(res, `${q.get('redirect_uri')}?code=${code}&state=${q.get('state')}`);
  }
  if (url.pathname === '/cognito/logout') return rediriger(res, q.get('logout_uri'));
  let texte = '';
  for await (const morceau of req) texte += morceau;
  const corps = new URLSearchParams(texte);
  if (url.pathname === '/cognito/oauth2/revoke') {
    renouvellements.delete(corps.get('token'));
    return json(res, 200, {});
  }
  const verifie =
    corps.get('grant_type') === 'refresh_token'
      ? renouvellements.delete(corps.get('refresh_token')) // un seul usage
      : codes.get(corps.get('code')) === createHash('sha256').update(corps.get('code_verifier') ?? '').digest('base64url');
  codes.delete(corps.get('code'));
  if (!verifie) return json(res, 400, { error: 'invalid_grant' });
  const nouveau = { access_token: randomUUID(), refresh_token: randomUUID() };
  acces.add(nouveau.access_token);
  renouvellements.add(nouveau.refresh_token);
  const identite = `x.${Buffer.from(JSON.stringify({ email: 'essai@example.org' })).toString('base64url')}.x`;
  return json(res, 200, { ...nouveau, id_token: identite, token_type: 'Bearer', expires_in: 3600 });
}

/** Ce que fait composants/cloud : une requête, un message de version 2. Un
 *  invité n'a que son pass, contrôlé par le hub (E07 AD-3). */
async function parAws(req, res, qui) {
  let texte = '';
  for await (const morceau of req) texte += morceau;
  const maintenant = Date.now();
  const r = await fetch(`${aws}/commandes/hub-e2e`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      version: 2, commandeId: randomUUID(), emiseLe: new Date(maintenant), expireLe: new Date(maintenant + 4000),
      ...qui, nature: 'humain', methode: req.method, chemin: req.url.replace(/^\/invite(?=\/)/, ''), ...(texte && { corps: JSON.parse(texte) }),
    }),
  });
  const { statut, corps } = await r.json();
  json(res, statut, corps ?? {});
}

createServer((req, res) => {
  const url = new URL(req.url, origine);
  if (url.pathname.startsWith('/cognito/')) return cognito(req, res, url);
  if (url.pathname.startsWith('/api/')) {
    if (!acces.has((req.headers.authorization ?? '').replace('Bearer ', ''))) return json(res, 401, { message: 'Unauthorized' });
    return parAws(req, res, { auteur: auteurDe(req) }).catch(() => json(res, 503, { motif: 'hub_injoignable' }));
  }
  if (url.pathname.startsWith('/invite/api/')) {
    const pass = (req.headers.authorization ?? '').replace(/^Bearer\s*/, '');
    return parAws(req, res, { auteur: { sujet: '', role: 'invite' }, ...(pass && { pass }) }).catch(() => json(res, 503, { motif: 'hub_injoignable' }));
  }
  if (url.pathname === '/acces.json') return json(res, 200, distant);
  const f = fichier(req);
  res.writeHead(200, { 'Content-Type': typeDe(f), 'Content-Security-Policy': regle });
  if (extname(f) === '.html') return res.end(page(readFileSync(f, 'utf8'), distant));
  createReadStream(f).pipe(res);
}).listen(port);
