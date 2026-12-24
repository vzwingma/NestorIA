// Sert la version web de l'application, pour les parcours de test seulement
// (E06 AD-8) :
// - port 4173 : comme à la maison, « /api » est relayé vers le hub ;
// - port 4174 : comme en ligne, avec un faux Cognito et une fausse API
//   distante, qui parle au hub à la place d'AWS (E06 story 3).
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
const jeton = process.env.NESTOR_IA_JETON ?? '';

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
  return json(res, 200, { ...nouveau, token_type: 'Bearer', expires_in: 3600 });
}

const lireHub = async (chemin) =>
  (await fetch(new URL(`/api/v1${chemin}`, hub), { headers: { Authorization: `Bearer ${jeton}` } })).json();

/** « GET /api/v1/maison », en attendant que le hub la serve (E05 story 3, étape B). */
async function maison(res) {
  const [version, statuts, pieces, equipements, groupes, alertes, carte] = await Promise.all(
    ['/hub', '/statuts', '/pieces', '/equipements', '/groupes', '/alertes?etat=ouverte', '/supervision/zigbee'].map(lireHub),
  );
  const coupeesAuMur = carte.pieces.flatMap((p) => p.equipements.filter((e) => e.coupeAuMur).map((e) => e.equipementId));
  json(res, 200, { ...version, ...statuts, ...pieces, ...equipements, ...groupes, ...alertes, coupeesAuMur });
}

createServer((req, res) => {
  const url = new URL(req.url, origine);
  if (url.pathname.startsWith('/cognito/')) return cognito(req, res, url);
  if (url.pathname.startsWith('/api/')) {
    if (!acces.has((req.headers.authorization ?? '').replace('Bearer ', ''))) return json(res, 401, { message: 'Unauthorized' });
    if (url.pathname.startsWith('/api/v1/supervision/')) return json(res, 403, { motif: 'hors_perimetre_distant' });
    if (url.pathname === '/api/v1/maison') return maison(res).catch(() => res.destroy());
    return relayer(req, res, { ...req.headers, authorization: `Bearer ${jeton}` });
  }
  if (url.pathname === '/acces.json') return json(res, 200, distant);
  const f = fichier(req);
  res.writeHead(200, { 'Content-Type': typeDe(f), 'Content-Security-Policy': regle });
  if (extname(f) === '.html') return res.end(page(readFileSync(f, 'utf8'), distant));
  createReadStream(f).pipe(res);
}).listen(port);
