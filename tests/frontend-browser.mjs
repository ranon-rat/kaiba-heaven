import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { createHash, randomBytes, randomUUID } from "node:crypto";
import { createServer } from "node:http";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";

const root = path.resolve("static");
const observed = [];
const challenges = new Map();
const solvedProofs = new Map();
let nextProofZeros = 2;
let failNextChallenge = false;
let failNextNotificationAction = false;
const png = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jU1sAAAAASUVORK5CYII=", "base64");
const audio = Buffer.alloc(44 + 8000 * 30);
audio.write("RIFF", 0);
audio.writeUInt32LE(audio.length - 8, 4);
audio.write("WAVEfmt ", 8);
audio.writeUInt32LE(16, 16);
audio.writeUInt16LE(1, 20);
audio.writeUInt16LE(1, 22);
audio.writeUInt32LE(8000, 24);
audio.writeUInt32LE(8000, 28);
audio.writeUInt16LE(1, 32);
audio.writeUInt16LE(8, 34);
audio.write("data", 36);
audio.writeUInt32LE(audio.length - 44, 40);
audio.fill(128, 44);

const user = (role = 1) => ({
  id: role,
  username: role === 1 ? "superadmin" : role === 2 ? "adminuser" : "normaluser",
  name: "Network Member",
  role_id: role,
  role_name: "member",
  disable: false,
  profile_picture_url: "/uploads/avatar.png",
  profile_banner_url: "/uploads/banner.png",
  created_at: "2026-11-01T00:00:00Z",
});
const track = {
  id: 1,
  title: "Night signal",
  subtitle: "A shared frequency",
  description: "## An evening track\n\n<script>window.xss=true</script>\n\n[Unsafe](javascript:alert(1))",
  music_url: "/music/track.wav",
  thumbnail_url: "/music/cover.png",
  original_url: "https://example.com/track",
  created_by: 1,
  created_by_username: "superadmin",
  categories: "Electronic",
  keywords: "ambient, night",
  created_at: "2026-11-01T00:00:00Z",
};
const tracks = [track];
const codeFence = String.fromCharCode(96).repeat(3);
const javascriptExample = 'const total = 1 < 2 && 3 > 0;\nconsole.log("<script>window.codeXSS=true</script>");\n';
const htmlExample = '<img src=x onerror="window.codeXSS=true">\n&lt;literal&gt; &amp;\n';
const unknownExample = '<script>window.codeXSS=true</script>\n';
const post = {
  id: 1,
  title: "A note from the network",
  content: "# A shared place\n\nHello **friends**.\n\n<img src=x onerror=window.xss=true>\n\n[Bad](javascript:alert(1))\n\n> A little note.",
  thumbnail_url: "/uploads/post.png",
  created_by: 1,
  created_by_username: "superadmin",
  categories: "Notes",
  keywords: "friends",
  created_at: "2026-11-01T00:00:00Z",
};
post.content += '\n\n' + codeFence + 'javascript\n' + javascriptExample + codeFence + '\n\n'
  + codeFence + 'html\n' + htmlExample + codeFence + '\n\n'
  + codeFence + 'not-a-language\n' + unknownExample + codeFence + '\n\n'
  + codeFence + '\nconst automatic = 42;\nconsole.log(automatic);\n' + codeFence + '\n\n'
  + '`plain <code> &lt;literal&gt;`';
const posts = [post, ...[3, 2, 4, null].map((owner, index) => ({
  ...post, id: 10 + index, created_by: owner,
  thumbnail_url: index === 3 ? null : post.thumbnail_url,
  created_by_username: owner === null ? null : 'member-' + owner,
}))];
const extraTracks = [3, 2, 4, null].map((owner, index) => ({
  ...track, id: 10 + index, created_by: owner,
  created_by_username: owner === null ? null : 'member-' + owner,
}));
const queuedTracks = Array.from({ length: 19 }, (_, index) => ({
  ...track, id: 100 + index, title: 'Queued track ' + (index + 1),
}));
const playlistTracks = [track, { ...track, id: 200, title: 'Playlist last track' }];
const playlists = [
  {id:7,name:'Friends playlist',description:'Shared music',created_by:1,created_by_username:'superadmin',thumbnail_url:null,background_url:null,categories:'Ambient',keywords:'friends'},
  {id:9,name:'Member playlist',description:'Music',created_by:3,created_by_username:'normaluser',thumbnail_url:null,background_url:null,categories:null,keywords:null},
];
const playlistMembers = new Map([[7, playlistTracks], [9, []]]);
const canManage = (actor, owner) => actor === 1 || actor === owner || (actor === 2 && (owner === null || owner === 3));
const catkeys = [{ id: 1, content: "ambient", is_keyword: true }, { id: 2, content: "Notes", is_keyword: false }];
let replies = [{ id: 1, user_id: 1, username: "superadmin", content: "# A reply\nHello **everyone**.", created_at: "2026-11-01T00:00:00Z" }];
replies[0].content += '\n\n' + codeFence + 'python\nprint("reply")\n' + codeFence;
let notifications = [
  {id:1, content:'@normaluser commented on your post', redirect_to:'/posts/individual.html?id=1#discussion'},
  {id:2, content:'@adminuser commented on your track', redirect_to:'/music/comments.html?id=1#discussion'},
  {id:3, content:'Unsafe <img src=x onerror=window.notificationXSS=true>', redirect_to:'javascript:window.notificationXSS=true'},
  ...Array.from({length:17}, (_, index) => ({id:index+4, content:'Older post reply '+index, redirect_to:'/posts/individual.html?id=1#discussion'})),
].map(item => ({...item, user_id:1, seen:false, created_at:'2026-11-26T12:00:00Z'}));
notifications.push({id:21, user_id:1, content:'Already seen reply', redirect_to:'/posts/individual.html?id=1#discussion', seen:true, created_at:'2026-11-25T12:00:00Z'});
notifications.push({id:101, user_id:3, content:'A reply to your track', redirect_to:'/music/comments.html?id=1#discussion', seen:false, created_at:'2026-11-26T12:00:00Z'});
const channels = [{id:1, name:'general', description:'General channel'}];
let failChannelSave = false;
let failMessageMutation = false;
let nextMessageID = 26;
let fixturePublicKey = null;
let expireNextAuthenticatedRequest = false;
let rejectDMKeyInfoRequests = false;
const serverKeys = new Map();
const keyInfoFor = (id) => serverKeys.get(id) ?? {id,public_key:null,encrypted_private_key:null};
const directMessages = [];
const cipherKeys = [];
const channelMessages = Array.from({length:25}, (_, index) => ({
  id:index + 1, from_id:1, towards_id:null, to_channel:1, content:`Message ${index + 1}`,
  created_at:`2026-11-26T12:00:${String(index).padStart(2, '0')}Z`, from_username:'superadmin', from_name:'Network Member', from_profile_picture:'/uploads/avatar.png',
  files_urls:'', files_ids:'', files_types:'',
}));

const server = createServer(async (req, res) => {
  try {
    const url = new URL(req.url ?? "/", "http://localhost");
    const pathname = url.pathname;
    const chunks = [];
    for await (const chunk of req) {
      chunks.push(chunk);
    }
    const raw = Buffer.concat(chunks).toString();
    const recorded = { method: req.method, path: pathname, query: url.search, token: req.headers.authorization, proof: req.headers['x-proof-of-work'], raw };
    observed.push(recorded);
    const json = (value, status = 200) => {
      res.writeHead(status, { "Content-Type": "application/json" });
      res.end(JSON.stringify(value));
    };
    const role = Number(req.headers.authorization?.replace("Bearer role-", ""));
    const valid = [1, 2, 3].includes(role);
    if (pathname === '/proof-of-work/') {
      if (req.method === 'GET') {
        if (failNextChallenge) {
          failNextChallenge = false;
          json({message: 'Verification unavailable. Please try again.'}, 503);
          return;
        }
        const intention = Number(url.searchParams.get('intention'));
        const jwt = randomUUID();
        const challenge = randomBytes(32).toString('hex');
        const zeros = nextProofZeros;
        nextProofZeros = 2;
        challenges.set(jwt, {challenge, intention, zeros});
        await sleep(30);
        json({jwt_challenge: jwt, challenge_string: challenge, min_zeros: zeros});
      } else {
        const input = JSON.parse(raw);
        const challenge = challenges.get(input.jwt_challenge);
        challenges.delete(input.jwt_challenge);
        if (!challenge || typeof input.Nonce !== 'string' || !createHash('sha256').update(challenge.challenge + input.Nonce).digest('hex').startsWith('0'.repeat(challenge.zeros))) {
          json({message: 'Invalid solution'}, 400);
          return;
        }
        const token = randomUUID();
        solvedProofs.set(token, challenge.intention);
        res.writeHead(200, {'Content-Type': 'text/plain; charset=utf-8'});
        res.end(token);
      }
      return;
    }
    const intention = new Map([
      ['/public/login', 0], ['/users/password-change', 1], ['/public/password-reset', 2],
    ]).get(pathname);
    if (intention !== undefined) {
      const proof = req.headers['x-proof-of-work']?.replace(/^Bearer /, '');
      if (!solvedProofs.has(proof) || solvedProofs.get(proof) !== intention) {
        json({message: 'Missing, reused or incorrect proof'}, 401);
        return;
      }
      solvedProofs.delete(proof);
    }
    if (pathname === "/public/login") {
      const input = JSON.parse(raw);
      if (input.password !== "password") {
        json({ message: "Password is not valid" }, 400);
      } else {
        const loginRole = input.username === "normaluser" ? 3 : input.username === "adminuser" ? 2 : 1;
        json({ token: `role-${loginRole}`, key_info:keyInfoFor(loginRole) });
      }
      return;
    }
    if (pathname === "/public/password-reset") {
      json({ message: "ok" });
      return;
    }
    const apiPath = /^\/(users|posts|music|playlist|catkeys|password-resets|notifications|public|messages|channels)\//.test(pathname) && !pathname.endsWith(".html");
    const protectedMedia = /^\/(uploads|music)\/.*\.(png|wav)$/.test(pathname);
    if (apiPath && valid && expireNextAuthenticatedRequest) {
      expireNextAuthenticatedRequest=false;
      json({message:'Session expired'},401);
      return;
    }
    if ((apiPath || protectedMedia) && !valid) {
      json({ message: "authentication required" }, 401);
      return;
    }
    if (protectedMedia) {
      res.writeHead(200, { "Content-Type": pathname.endsWith("wav") ? "audio/wav" : "image/png" });
      res.end(pathname.endsWith("wav") ? audio : png);
      return;
    }
    if (pathname === '/notifications/not-seen') {
      json({count:notifications.filter(item => item.user_id === role && !item.seen).length});
    } else if (pathname === '/notifications/search') {
      const search = url.searchParams.get('search')?.toLowerCase() ?? '';
      const seen = url.searchParams.get('seen');
      const page = Number(url.searchParams.get('page')) || 1;
      const after = Number(url.searchParams.get('after-id')) || 0;
      const items = notifications.filter(item => item.user_id === role && item.id > after && item.content.toLowerCase().includes(search) && (seen === null || item.seen === (seen === 'true')));
      json(items.slice((page-1)*18, page*18));
    } else if (pathname === '/notifications/make-seen' || pathname === '/notifications/seen' || pathname === '/notifications/delete-all') {
      if (failNextNotificationAction) {
        failNextNotificationAction = false;
        json({message:'Notification update failed. Please try again.'}, 503);
      } else {
        if (req.method === 'PUT') {
          const ids = pathname === '/notifications/seen' ? JSON.parse(raw).ids : null;
          notifications.filter(item => item.user_id === role && (!ids || ids.includes(item.id))).forEach(item => { item.seen = true; });
        } else if (req.method === 'DELETE') {
          notifications = notifications.filter(item => item.user_id !== role);
        }
        json({message:'done'});
      }
    } else if (pathname === "/users/me") {
      json(user(role));
    } else if (pathname === "/users/individual") {
      const id = Number(url.searchParams.get("id")) || role;
      json(id === 4 ? { ...user(2), id: 4, username: 'otheradmin' } : {...user(id), public_key:fixturePublicKey});
    } else if (pathname === "/users/search") {
      json({ users: [user(1), user(2), user(3)], hasMore: false });
    } else if (pathname === "/users/key-info") {
      if (rejectDMKeyInfoRequests) {json({message:"DMs must not call key-info"},500);return;}
      if (req.method === 'PUT') {
        serverKeys.set(role,{id:role,...JSON.parse(raw)});
        json({message:'done'});
      } else json(keyInfoFor(role));
    } else if (pathname === "/channels/get-all") {
      json(channels);
    } else if ((pathname === "/channels/new" && req.method === "POST") || (pathname === "/channels/update" && req.method === "PUT")) {
      if (role !== 1) {
        json({message:"Forbidden"}, 403);
      } else if (failChannelSave) {
        failChannelSave = false;
        json({message:"Could not save channel. Try again."}, 503);
      } else {
        const data = await new Response(Buffer.concat(chunks), {headers:{"Content-Type":req.headers['content-type']}}).formData();
        const id = pathname.endsWith('/new') ? channels.length + 1 : Number(data.get('id'));
        const saved = {id, name:String(data.get('name')), description:String(data.get('description'))};
        const existing = channels.find(item => item.id === id);
        if (existing) Object.assign(existing, saved); else channels.push(saved);
        json({message:'done', id});
      }
    } else if (pathname === "/channels/delete") {
      const id = Number(url.searchParams.get('id'));
      if (role !== 1) json({message:'Forbidden'},403);
      else {
        channels.splice(channels.findIndex(item => item.id === id),1);
        for (let i=channelMessages.length-1;i>=0;i--) if(channelMessages[i].to_channel === id) channelMessages.splice(i,1);
        json({message:'done'});
      }
    } else if (pathname === "/channels/full-info") {
      json({
        ...channels.find(item => item.id === Number(url.searchParams.get('id'))), channel_image_url: null,
        created_by: 1, created_by_username: "superadmin", updated_by: 0, updated_by_username: "",
        created_at: "2026-11-26T12:00:00Z", updated_at: "2026-11-26T12:00:00Z",
      });
    } else if (pathname === "/messages/dms") {
      const peer = Number(url.searchParams.get('towards_id'));
      json(directMessages.filter(item => (item.from_id === role && item.towards_id === peer) || (item.from_id === peer && item.towards_id === role)).slice().reverse());
    } else if (pathname === "/messages/channels") {
      const page = Number(url.searchParams.get("page")) || 1;
      const sorted = channelMessages.filter(item => item.to_channel === Number(url.searchParams.get('channel_id'))).sort((left, right) => right.id - left.id);
      json(sorted.slice((page - 1) * 18, page * 18));
    } else if (['/messages/modify-message','/messages/delete-message','/messages/delete-file-upload'].includes(pathname)) {
      const input = req.method === 'PUT' ? JSON.parse(raw) : {id:Number(url.searchParams.get('id'))};
      let target;
      const fileAction = pathname.endsWith('delete-file-upload');
      let item;
      for (const items of [channelMessages,directMessages]) {
        const found = items.find(message => fileAction ? message.files_ids.split(',').map(Number).includes(input.id) : message.id === input.id);
        if(found) {target=items;item=found;break;}
      }
      if (failMessageMutation) {failMessageMutation=false;json({message:'Could not update message. Try again.'},503);}
      else if (!item || (item.from_id !== role && !(pathname.endsWith('delete-message') && item.to_channel !== null && role === 1))) json({message:'Forbidden'},403);
      else if (pathname.endsWith('modify-message')) {
        if (!input.content.trim() && !item.files_ids) json({message:'A message needs content or files.'},400);
        else {item.content=input.content;json({message:'done',message_data:{...item,event:'updated'}});}
      } else if(fileAction) {
        const ids=item.files_ids.split(',').map(Number), urls=item.files_urls.split(','), types=item.files_types.split(',');
        const index=ids.indexOf(input.id);ids.splice(index,1);urls.splice(index,1);types.splice(index,1);
        Object.assign(item,{files_ids:ids.join(','),files_urls:urls.join(','),files_types:types.join(',')});
        const deleted=!item.content && !ids.length;
        if(deleted) target.splice(target.indexOf(item),1);
        json({message:'done',message_data:{...item,event:deleted?'deleted':'updated'}});
      } else {target.splice(target.indexOf(item),1);json({message:'done'});}
    } else if (pathname === "/messages/new-message" && req.method === "POST") {
      const data = await new Response(Buffer.concat(chunks), {headers:{"Content-Type":req.headers['content-type']}}).formData();
      const target = data.has('to_channel') ? channelMessages : directMessages;
      const message = {id:nextMessageID++, from_id:role, from_username:user(role).username, from_name:user(role).name, from_profile_picture:user(role).profile_picture_url,
        towards_id:data.has('towards_id') ? Number(data.get('towards_id')) : null,
        to_channel:data.has('to_channel') ? Number(data.get('to_channel')) : null,
        content:String(data.get('content')), created_at:'2026-11-26T13:00:00Z', files_urls:'', files_ids:'', files_types:''};
      const files=data.getAll('file');
      message.files_urls=files.map((_,index)=>'/uploads/attachment-'+message.id+'-'+index+'.png').join(',');
      message.files_ids=files.map((_,index)=>message.id*10+index).join(',');
      message.files_types=files.map(file=>file.type.startsWith('image/')?2:1).join(',');
      target.push(message);
      json({ message: "done", id: message.id, message_data:message });
    } else if (pathname === "/messages/talked-to") {
      const latest=new Map();
      for(const message of directMessages) {
        const peer=message.from_id===role?message.towards_id:message.from_id;
        if(message.from_id!==role&&message.towards_id!==role) continue;
        if(!latest.has(peer)||latest.get(peer).id<message.id) latest.set(peer,message);
      }
      json([...latest].map(([peer,message])=>({user_id:peer,name:user(peer).name,username:user(peer).username,profile_picture_url:user(peer).profile_picture_url,last_message_id:message.id,last_message:message.content,last_message_at:message.created_at,from_id:message.from_id,towards_id:message.towards_id})));
    } else if (pathname === "/messages/cipherkey/new") {
      const key = {id:cipherKeys.length + 1, from_id:role, ...JSON.parse(raw)};
      cipherKeys.push(key);
      json(key);
    } else if (pathname === "/messages/password/reset") {
      if (JSON.parse(raw).confirmation !== 'DELETE MY DMS') {json({message:'confirmation required'},400);return;}
      for(let i=directMessages.length-1;i>=0;i--) if(directMessages[i].from_id===role||directMessages[i].towards_id===role) directMessages.splice(i,1);
      for(let i=cipherKeys.length-1;i>=0;i--) if(cipherKeys[i].from_id===role||cipherKeys[i].towards_id===role) cipherKeys.splice(i,1);
      json({message:'done'});
    } else if (pathname === "/messages/cipherkeys/update") {
      for(const value of JSON.parse(raw)){const key=cipherKeys.find(key=>key.id===value.id&&key.from_id===role);if(key) key.encrypted_shared_secret=value.encrypted_shared_secret;}
      json({message:'done'});
    } else if (pathname === "/messages/cipherkeys/get-all") {
      json(cipherKeys.filter(key => key.from_id === role || key.towards_id === role));
    } else if (pathname === "/music/new" && req.method === "POST") {
      const input = JSON.parse(raw);
      await sleep(250);
      if (input.original_url.endsWith("/fail")) {
        json({ message: "The music link could not be downloaded." }, 500);
      } else {
        const created = {
          ...track,
          ...input,
          id: tracks.length + 1,
          title: input.title || "Original track title",
          categories: input.categories.join(", "),
          keywords: input.keywords.join(", "),
          created_by: role,
          created_by_username: user(role).username,
        };
        tracks.push(created);
        json({ id: created.id });
      }
    } else if (pathname === "/music/search") {
      const search = url.searchParams.get("search_title");
      const page = Number(url.searchParams.get("page")) || 1;
      const items = search === "queue" ? queuedTracks : tracks;
      json(search === "empty" ? [] : items.slice((page - 1) * 18, page * 18));
    } else if (pathname === '/playlist/new' || pathname === '/playlist/put') {
      const form = await new Response(Buffer.concat(chunks), { headers: {'Content-Type':req.headers['content-type']} }).formData();
      const existing = playlists.find(item => item.id === Number(form.get('id')));
      if (pathname === '/playlist/put' && (!existing || !canManage(role, existing.created_by))) {
        json({message:'Forbidden'},403);
      } else {
        const item = existing ?? {id:Math.max(...playlists.map(item=>item.id))+1,created_by:role,created_by_username:user(role).username,thumbnail_url:null,background_url:null};
        Object.assign(item,{name:form.get('name'),description:form.get('description'),categories:form.getAll('categories').join(', '),keywords:form.getAll('keywords').join(', ')});
        for (const field of ['thumbnail','background']) {
          if (form.get(field)) {
            item[field+'_url']='/uploads/playlist-'+item.id+'-'+field+'.png';
          }
        }
        if (!existing) {
          playlists.push(item);
          playlistMembers.set(item.id,[]);
        }
        json(existing ? {message:'done'} : {id:item.id});
      }
    } else if (pathname === '/playlist/individual') {
      const item=playlists.find(item=>item.id===Number(url.searchParams.get('id')));
      json(item ?? {message:'Not found'},item?200:404);
    } else if (pathname.startsWith('/playlist/members/')) {
      const input=JSON.parse(raw);
      const playlist=playlists.find(item=>item.id===input.playlist_id);
      if (!playlist || playlist.created_by !== role) {
        json({message:'Forbidden'},401);
      } else {
        const members=playlistMembers.get(playlist.id);
        if (req.method==='POST') {
          members.push(tracks.find(item=>item.id===input.music_id));
        } else {
          const index=members.findIndex(item=>item.id===input.music_id);
          if(index>=0) members.splice(index,1);
        }
        json({message:'done'});
      }
    } else if (pathname === "/playlist/search") {
      json(playlists.filter(item=>item.name.toLowerCase().includes((url.searchParams.get('search')??'').toLowerCase())));
    } else if (pathname === "/music/playlist") {
      json(playlistMembers.get(Number(url.searchParams.get('id'))) ?? []);
    } else if (pathname === "/music/individual" || pathname === "/music/update") {
      const input = req.method === 'PUT' ? JSON.parse(raw) : null;
      const id = input?.id ?? Number(url.searchParams.get("id"));
      const collection = [tracks, extraTracks, queuedTracks, playlistTracks].find((items) => items.some((item) => item.id === id));
      const item = collection?.find((value) => value.id === id);
      if (!item) {
        json({ message: 'Not found' }, 404);
      } else if (req.method !== 'GET' && !canManage(role, item.created_by)) {
        json({ message: 'Forbidden' }, 403);
      } else if (req.method === 'DELETE') {
        collection.splice(collection.indexOf(item), 1);
        json({ message: 'done' });
      } else if (req.method === 'PUT') {
        Object.assign(item, input, { categories: input.categories.join(', '), keywords: input.keywords.join(', ') });
        json({ message: 'done' });
      } else {
        json(item);
      }
    } else if (pathname === '/posts/new' || pathname === '/posts/update') {
      const body = await new Response(Buffer.concat(chunks), { headers: { 'Content-Type': req.headers['content-type'] } }).formData();
      recorded.form = { title: body.get('title'), content: body.get('content'), categories: body.getAll('categories'), keywords: body.getAll('keywords'), thumbnail: body.get('thumbnail')?.name };
      const item = pathname === '/posts/update' ? posts.find((entry) => entry.id === Number(body.get('id'))) : null;
      await sleep(150);
      if (pathname === '/posts/update' && (!item || !canManage(role, item.created_by))) {
        json({ message: 'Forbidden' }, 403);
      } else if (body.get('title') === 'Fail saving') {
        json({ message: 'Post could not be saved.' }, 500);
      } else {
        const saved = item ?? { ...post, id: Math.max(...posts.map((entry) => entry.id)) + 1, created_by: role, created_by_username: user(role).username, thumbnail_url: null };
        Object.assign(saved, {
          title: body.get('title'), content: body.get('content'),
          categories: body.getAll('categories').join(', '), keywords: body.getAll('keywords').join(', '),
        });
        if (body.get('thumbnail')) {
          saved.thumbnail_url = '/uploads/post-' + saved.id + '.png';
        }
        if (!item) {
          posts.push(saved);
        }
        json(item ? { message: 'done' } : { id: saved.id });
      }
    } else if (pathname === "/posts/search" || pathname === "/posts/by-user") {
      json(posts);
    } else if (pathname === "/posts/individual") {
      const id = Number(url.searchParams.get('id'));
      const item = posts.find((entry) => entry.id === id);
      if (!item) {
        json({ message: 'Not found' }, 404);
      } else if (req.method === 'DELETE') {
        if (!canManage(role, item.created_by)) {
          json({ message: 'Forbidden' }, 403);
        } else {
          posts.splice(posts.indexOf(item), 1);
          json({ message: 'done' });
        }
      } else {
        json(item);
      }
    } else if (pathname === "/catkeys/") {
      if (req.method === 'DELETE') {
        if (role !== 1) {
          json({ message: 'Forbidden' }, 403);
        } else {
          const index = catkeys.findIndex((item) => item.id === Number(url.searchParams.get('id')));
          catkeys.splice(index, 1);
          json({ message: 'done' });
        }
      } else {
        json(catkeys);
      }
    } else if (pathname === "/password-resets/") {
      json([{ id: 1, username: "normaluser", user_id: 3, expires_at: "2026-11-26T00:00:00Z" }]);
    } else if (pathname.endsWith("/comments/new")) {
      const input = JSON.parse(raw);
      replies.push({ id: replies.length + 1, user_id: role, username: user(role).username, content: input.content, created_at: "2026-11-25T00:00:00Z" });
      json({ message: "done" });
    } else if (pathname.includes("/comments/")) {
      json(replies);
    } else if (pathname === "/public/unlog") {
      json({ message: "done" });
    } else if (apiPath) {
      json({ message: "done", id: 4 });
    } else {
      const relative = decodeURIComponent(pathname === "/" ? "/index.html" : pathname);
      const filename = path.resolve(root, `.${relative}`);
      if (!filename.startsWith(root + path.sep)) {
        res.writeHead(403).end();
        return;
      }
      const types = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".jpg": "image/jpeg", ".gif": "image/gif", ".png": "image/png", ".svg": "image/svg+xml" };
      const content = await readFile(filename);
      res.writeHead(200, { "Content-Type": types[path.extname(filename)] ?? "application/octet-stream" });
      res.end(content);
    }
  } catch {
    res.writeHead(404).end("Not found");
  }
});
await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
const origin = `http://127.0.0.1:${server.address().port}`;
const profileDir = await mkdtemp(path.join(tmpdir(), "kaiba-chrome-"));
const chrome = spawn(process.env.CHROME_BIN ?? "google-chrome", [
  "--headless=new", "--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage",
  "--remote-debugging-port=0", `--user-data-dir=${profileDir}`, "--autoplay-policy=no-user-gesture-required", "about:blank",
], { stdio: "ignore" });
let socket;
const errors = [];
const pending = new Map();
let nextID = 1;

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

try {
  let port;
  for (let i = 0; i < 150; i++) {
    try {
      port = (await readFile(path.join(profileDir, "DevToolsActivePort"), "utf8")).split("\n")[0];
      break;
    } catch {
      await sleep(100);
    }
  }
  assert.ok(port, "Chrome did not start");
  const targets = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
  const target = targets.find((item) => item.type === "page");
  socket = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise((resolve) => socket.addEventListener("open", resolve, { once: true }));
  socket.addEventListener("message", (event) => {
    const message = JSON.parse(String(event.data));
    if (message.id) {
      const promise = pending.get(message.id);
      if (promise) {
        pending.delete(message.id);
        clearTimeout(promise.timer);
        if (message.error) {
          promise.reject(new Error(message.error.message));
        } else {
          promise.resolve(message.result);
        }
      }
    } else if (message.method === "Runtime.exceptionThrown") {
      errors.push(message.params.exceptionDetails.text + ": " + (message.params.exceptionDetails.exception?.description ?? ""));
    }
  });
  const send = (method, params = {}) => new Promise((resolve, reject) => {
    const id = nextID++;
    const timer = setTimeout(() => { pending.delete(id); reject(new Error(`Browser command timed out: ${method}`)); }, 20000);
    pending.set(id, { resolve, reject, timer });
    socket.send(JSON.stringify({ id, method, params }));
  });
  const evaluate = async (expression) => {
    const result = await send("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true, userGesture: true });
    if (result.exceptionDetails) {
      throw new Error(result.exceptionDetails.exception?.description ?? result.exceptionDetails.text);
    }
    return result.result.value;
  };
  const waitFor = async (expression) => {
    for (let i = 0; i < 200; i++) {
      if (await evaluate(expression)) {
        return;
      }
      await sleep(50);
    }
    console.error(await evaluate("JSON.stringify({url:location.href,status:[...document.querySelectorAll('.notice:not([hidden])')].map(node=>node.textContent)})"));
    throw new Error(`Timed out: ${expression}`);
  };
  const route = async (href, selector) => {
    await evaluate(`import('/js/lib/navigation.js').then(module => module.navigate(${JSON.stringify(href)}))`);
    await waitFor(`Boolean(document.querySelector(${JSON.stringify(selector)}))`);
  };
  const screenshot = async (name) => {
    const result = await send("Page.captureScreenshot", { format: "png" });
    await writeFile(path.join(tmpdir(), `kaiba-${name}.png`), Buffer.from(result.data, "base64"));
  };
  const checkPasswordVisibility = async (form, name = 'password') => {
    const selector = `${form} [name="${name}"]`;
    const before = await evaluate(`document.querySelector(${JSON.stringify(selector)}).value`);
    await evaluate(`document.querySelector(${JSON.stringify(selector)}).closest('.password-control').querySelector('button').click()`);
    assert.deepEqual(await evaluate(`(()=>{const input=document.querySelector(${JSON.stringify(selector)});return {type:input.type,value:input.value,pressed:input.closest('.password-control').querySelector('button').getAttribute('aria-pressed')}})()`),{type:'text',value:before,pressed:'true'});
    await evaluate(`document.querySelector(${JSON.stringify(selector)}).closest('.password-control').querySelector('button').click()`);
    assert.equal(await evaluate(`document.querySelector(${JSON.stringify(selector)}).type`),'password');
  };
  const checkAvatarLayer = async () => {
    assert.equal(await evaluate(`(() => {
      const card = document.querySelector('.user-card');
      card.scrollIntoView({block: 'center'});
      const avatar = card.querySelector('.avatar');
      const banner = card.querySelector('.user-card-banner');
      const avatarRect = avatar.getBoundingClientRect();
      const bannerRect = banner.getBoundingClientRect();
      const overlapTop = Math.max(avatarRect.top, bannerRect.top);
      const overlapBottom = Math.min(avatarRect.bottom, bannerRect.bottom);
      if (overlapBottom <= overlapTop) return false;
      const layers = document.elementsFromPoint(avatarRect.left + avatarRect.width / 2, (overlapTop + overlapBottom) / 2);
      const foremost = layers.find(node => node.closest('.avatar, .user-card-banner'));
      return foremost?.closest('.avatar') === avatar;
    })()`), true, 'The profile photo must appear above the banner');
  };
  await send("Runtime.enable");
  await send("Page.enable");
  await send("Emulation.setDeviceMetricsOverride", { width: 1440, height: 1000, deviceScaleFactor: 1, mobile: false });
  await send("Page.navigate", { url: origin + "/login/index.html" });
  await waitFor("Boolean(document.querySelector('#auth-form')) && document.body.dataset.screen === 'login'");
  await waitFor("Boolean(document.querySelector('#auth-form .password-toggle'))");
  await evaluate("document.querySelector('#auth-form [name=password]').value='visibility check'");
  await checkPasswordVisibility('#auth-form');
  await screenshot("login-desktop");
  await waitFor("document.body.style.getPropertyValue('--section-background') !== ''");
  const loginBackground = await evaluate("document.body.style.getPropertyValue('--section-background')");
  const backgroundManifest = await (await fetch(origin+'/images/backgrounds.json')).json();
  assert.ok(backgroundManifest.includes('/images/red%20circuit.jpg'));
  assert.ok(backgroundManifest.includes('/images/chinese%20dragon.gif'));
  await evaluate("window.confirm = () => true");
  // Leaving a page cancels a hard challenge before it sends a login or solution.
  nextProofZeros = 64;
  await evaluate(`document.querySelector('[name=username]').value='superadmin'; document.querySelector('[name=password]').value='wrong'; document.querySelector('#auth-form').requestSubmit()`);
  await waitFor("document.querySelector('#auth-form button[type=submit]').disabled");
  await sleep(100);
  await evaluate("document.querySelector('.login-panel a[href=\"/password-reset/index.html\"]').click()");
  await waitFor("document.body.dataset.screen === 'password-reset'");
  await sleep(100);
  assert.equal(observed.filter(item => item.path === '/public/login').length, 0);
  assert.equal(observed.filter(item => item.path === '/proof-of-work/' && item.method === 'POST').length, 0);
  await evaluate("document.querySelector('.login-panel a[href=\"/login/index.html\"]').click()");
  await waitFor("document.body.dataset.screen === 'login'");
  failNextChallenge = true;
  const challengesBefore = observed.filter(item => item.path === '/proof-of-work/' && item.method === 'GET').length;
  await evaluate(`document.querySelector('[name=username]').value='superadmin'; document.querySelector('[name=password]').value='wrong'; document.querySelector('#auth-form').requestSubmit(); document.querySelector('#auth-form').requestSubmit()`);
  await waitFor("document.querySelector('#auth-status').textContent.includes('Verification unavailable') && !document.querySelector('#auth-form button[type=submit]').disabled");
  assert.equal(observed.filter(item => item.path === '/proof-of-work/' && item.method === 'GET').length, challengesBefore + 1);
  await evaluate(`document.querySelector('[name=username]').value='superadmin'; document.querySelector('[name=password]').value='wrong'; document.querySelector('#auth-form').requestSubmit()`);
  await waitFor("document.querySelector('#auth-status').textContent.includes('Password is not valid')");
  await evaluate(`document.querySelector('[name=password]').value='password'; document.querySelector('#auth-form').requestSubmit()`);
  await waitFor("location.pathname === '/users/profile.html' && document.querySelector('#profile h1')?.textContent === 'Network Member'");
  assert.equal(await evaluate("localStorage.getItem('kaiba.token')"), "role-1");
  await waitFor("document.querySelector('[data-notification-count]').textContent === '20'");
  await evaluate("document.querySelector('#sidebar [data-nav=notifications]').click()");
  await waitFor("document.querySelectorAll('.notification-row').length === 18");
  assert.equal(await evaluate("document.querySelector('#notifications-mark-seen').textContent"), 'Mark all seen');
  assert.equal(await evaluate("document.querySelector('[data-nav=notifications]').getAttribute('aria-current')"), 'page');
  assert.equal(await evaluate("document.querySelector('[data-notification-id=\"3\"]').tagName"), 'ARTICLE');
  assert.equal(await evaluate("document.querySelector('[data-notification-id=\"3\"]').textContent.includes('<img src=x') && !document.querySelector('.notification-row img, .notification-row script') && window.notificationXSS !== true"), true);
  await screenshot('notifications-desktop');
  await waitFor("document.querySelectorAll('.notification-row[data-seen=true]').length > 0");
  assert.equal(notifications.find(item => item.id === 18).seen, false, 'Below-the-fold notifications stay unread');
  assert.equal(notifications.find(item => item.id === 101).seen, false, 'Other accounts stay unread');
  assert.equal(await evaluate("document.querySelectorAll('.notification-row').length"), 18, 'Automatic acknowledgement keeps pagination and rows stable');
  const automaticSeen = observed.filter(item => item.path === '/notifications/seen');
  assert.ok(automaticSeen.length > 0);
  assert.ok(automaticSeen.every(item => JSON.parse(item.raw).ids.length > 0));

  await evaluate("document.querySelector('[data-next]').click()");
  await waitFor("document.querySelector('[data-page-label]').textContent === 'Page 2' && document.querySelectorAll('.notification-row').length === 2");
  await evaluate("document.querySelector('[data-previous]').click()");
  await waitFor("Boolean(document.querySelector('[data-notification-id=\"1\"]'))");
  await evaluate("document.querySelector('[data-notification-id=\"1\"]').click()");
  await waitFor("location.pathname === '/posts/individual.html' && location.hash === '#discussion' && Boolean(document.querySelector('#post-detail h1'))");
  await route('/notifications/index.html', '.notification-row');
  await evaluate("document.querySelector('#notifications-form [name=seen]').value=''; document.querySelector('#notifications-form [name=search]').value='track'; document.querySelector('#notifications-form').requestSubmit()");
  await waitFor("document.querySelectorAll('.notification-row').length === 1");
  await evaluate("document.querySelector('[data-notification-id=\"2\"]').click()");
  await waitFor("location.pathname === '/music/comments.html' && location.hash === '#discussion' && Boolean(document.querySelector('#music-detail h1'))");
  await route('/notifications/index.html', '.notification-row');
  failNextNotificationAction = true;
  await evaluate("document.querySelector('#notifications-mark-seen').click()");
  await waitFor("document.querySelector('#notifications-status').textContent.includes('update failed') && !document.querySelector('#notifications-mark-seen').disabled");
  assert.equal(Number(await evaluate("document.querySelector('[data-notification-count]').textContent")), notifications.filter(item => item.user_id === 1 && !item.seen).length);
  await evaluate("document.querySelector('#notifications-mark-seen').click()");
  await waitFor("document.querySelector('#notifications-status').textContent === 'All notifications marked as seen.' && document.querySelectorAll('.notification-row').length === 0");
  assert.equal(await evaluate("[...document.querySelectorAll('[data-notification-count]')].every(node => node.hidden)"), true);
  await evaluate("document.querySelector('#notifications-form [name=seen]').value='true'; document.querySelector('#notifications-form').requestSubmit()");
  await waitFor("document.querySelectorAll('.notification-row[data-seen=true]').length === 18");
  await evaluate("window.confirm=()=>false; document.querySelector('#notifications-delete-all').click()");
  assert.equal(notifications.filter(item => item.user_id === 1).length, 21);
  await evaluate("window.confirm=()=>true; document.querySelector('#notifications-delete-all').click()");
  await waitFor("document.querySelector('#notifications-status').textContent === 'Notifications deleted.' && document.querySelectorAll('.notification-row').length === 0");
  assert.equal(notifications.filter(item => item.user_id === 3).length, 1);
  notifications.push(...[201,202].map(id => ({id,user_id:1,content:'New reply '+id,redirect_to:'/posts/individual.html?id=1',seen:false,created_at:'2026-11-26T12:00:00Z'})));
  await route('/notifications/index.html', '.notification-row');
  await waitFor("document.querySelector('#notifications-status').textContent === 'All notifications marked as seen.' && document.querySelectorAll('.notification-row[data-seen=true]').length === 2");
  assert.equal(await evaluate("[...document.querySelectorAll('[data-notification-count]')].every(node => node.hidden)"), true);
  await evaluate("document.querySelector('#notifications-delete-all').click()");
  await waitFor("document.querySelectorAll('.notification-row').length === 0");

  await route('/users/profile.html', '#profile h1');
  const loginProofs = observed.filter(item => item.path === '/public/login').map(item => item.proof);
  assert.equal(loginProofs.length, 2);
  assert.equal(new Set(loginProofs).size, 2, 'Each login attempt needs a fresh proof');
  assert.equal(await evaluate("document.querySelector('[data-nav=profile]').getAttribute('aria-current')"), "page");
  await route("/users/profile.html?id=3", "#profile h1");
  assert.equal(await evaluate("document.querySelector('[data-nav=profile]').hasAttribute('aria-current')"), false);
  await route("/users/profile.html?id=1", "#profile h1");
  assert.equal(await evaluate("document.querySelector('[data-nav=profile]').getAttribute('aria-current')"), "page");
  // Click the empty corner of each card through the browser's actual hit testing.
  for (const [href, selector, detail] of [
    ['/users/index.html', '.user-card', '#profile h1'],
    ['/music/index.html', '.music-card', '#music-detail h1'],
    ['/posts/index.html', '.post-card', '#post-detail h1'],
    ['/playlists/index.html', '.post-card', '#playlist-detail h1'],
  ]) {
    await route(href, selector);
    if (selector === '.user-card') {
      await waitFor("document.querySelector('.user-card .avatar img')?.naturalWidth > 0 && document.querySelector('.user-card-banner img')?.naturalWidth > 0");
      await checkAvatarLayer();
      await screenshot('members-desktop');
    }
    const point = await evaluate(`(() => {
      const card = document.querySelector(${JSON.stringify(selector)});
      card.scrollIntoView({block: 'center'});
      const rect = card.getBoundingClientRect();
      const x = rect.right - 6;
      const y = rect.bottom - 6;
      const primary = card.querySelector('.card-primary');
      return { x, y, href: primary.href, hit: document.elementFromPoint(x, y)?.closest('a')?.href };
    })()`);
    assert.equal(point.hit, point.href);
    await evaluate(`document.querySelector(${JSON.stringify(selector)}).querySelector('.card-primary').click()`);
    await waitFor(`location.href === ${JSON.stringify(point.href)} && Boolean(document.querySelector(${JSON.stringify(detail)}))`);
  }
  assert.deepEqual(await evaluate(`(async () => {
    const {messageRow}=await import('/js/lib/ui/message-header.js');
    const {row:header}=messageRow({from_id:2,from_name:'<img src=x onerror=window.senderXSS=true>',from_username:'member',from_profile_picture:null,created_at:'2026-12-03T12:00:00Z'},1);
    return {fallback:header.querySelector('.message-avatar').dataset.fallback,unsafe:Boolean(header.querySelector('img,script,[onerror]')),name:header.querySelector('strong').textContent};
  })()`), {fallback:'<',unsafe:false,name:'<img src=x onerror=window.senderXSS=true>'});
  assert.deepEqual(await evaluate(`(async () => {
    const {createMessageFeed}=await import('/js/lib/ui/message-feed.js');
    const {messageRow}=await import('/js/lib/ui/message-header.js');
    const root=document.createElement('div');root.className='message-list';
    root.style.cssText='position:fixed;top:0;left:0;width:260px;height:150px;overflow:auto;z-index:100';document.body.append(root);
    const make=(id,from_id)=>({id,from_id,from_name:from_id===1?'A':'B',from_username:from_id===1?'a':'b',from_profile_picture:null,created_at:'2026-12-03T12:00:00Z'});
    const values=Array.from({length:11},(_,index)=>make(index+1,index===8?2:1));
    const feed=createMessageFeed({root,pageSize:100,load:async()=>[...values],render:item=>messageRow(item,1).row,key:item=>item.id,groupKey:item=>item.from_id,empty:()=>document.createElement('p'),onError:error=>{throw error;}});
    const visible=()=>[...root.querySelectorAll('.message-row')].filter(row=>getComputedStyle(row.querySelector('.message-avatar-link')).visibility==='visible').map(row=>Number(row.dataset.messageId));
    await feed.reset();
    const initial=visible();
    const retained=root.querySelector('[data-message-id="11"]');
    feed.append(make(12,1));const appended=visible();
    const preserved=root.querySelector('[data-message-id="11"]')===retained;
    feed.append(make(13,2));const switched=visible();
    feed.remove(13);feed.remove(9);const joined=visible();
    feed.remove(12);const deletedLast=visible();
    feed.update(make(8,2));const split=visible();
    feed.update(make(8,1));values.unshift(make(0,1));await feed.refresh();feed.redraw();
    const restored=visible();
    const starts=[...root.querySelectorAll('[data-group-start="true"]')].map(row=>Number(row.dataset.messageId));
    const last=root.querySelector('[data-message-id="11"]');
    const avatar=last.querySelector('.message-avatar-link').getBoundingClientRect();
    const bubble=last.querySelector('.message-bubble').getBoundingClientRect();
    const aligned=Math.abs(avatar.bottom-bubble.bottom)<2;
    feed.destroy();root.remove();
    return {initial,appended,preserved,switched,joined,deletedLast,split,restored,starts,aligned};
  })()`), {initial:[8,9,11],appended:[8,9,12],preserved:true,switched:[8,9,12,13],joined:[12],deletedLast:[11],split:[7,8,11],restored:[11],starts:[0],aligned:true});
  assert.deepEqual(await evaluate(`(async () => {
    const {createMessageFeed}=await import('/js/lib/ui/message-feed.js');
    const root=document.createElement('div');
    root.style.cssText='position:fixed;top:0;left:0;width:200px;height:120px;overflow:auto;z-index:100';
    document.body.append(root);
    let release;
    const page=new Promise(resolve=>{release=resolve});
    const feed=createMessageFeed({root,pageSize:3,load:n=>n===1?page:Promise.resolve([]),render:item=>{const node=document.createElement('article');node.style.height='80px';node.style.flexShrink='0';node.textContent=String(item.id);return node;},key:item=>item.id,empty:()=>document.createElement('p'),onError:error=>{throw error;}});
    const loading=feed.reset();
    feed.append({id:20});
    release([{id:19},{id:18},{id:17}]);
    await loading;
    const preserved=root.querySelector('[data-message-id="20"]');
    feed.append({id:20},true);
    feed.append({id:22});
    feed.append({id:21});
    await new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve)));
    const ordered=[...root.children].map(node=>Number(node.dataset.messageId));
    const same=root.querySelector('[data-message-id="20"]')===preserved;
    root.scrollTop=0;
    root.dispatchEvent(new Event('scroll'));
    feed.append({id:23});
    const stayed=root.scrollTop===0;
    feed.destroy();root.remove();
    return {ordered,same,stayed};
  })()`), {ordered:[17,18,19,20,21,22],same:true,stayed:true});
  await route("/channels/index.html?channel-id=1", "#channel-messages .message-bubble");
  await waitFor("document.querySelectorAll('#channel-messages .message-bubble').length === 18");
  assert.equal(await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-text').textContent.trim()"), "Message 25");
  await waitFor("document.querySelector('#channel-messages .message-row:last-child .message-avatar img')?.naturalWidth > 0");
  assert.equal(await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-author-name').textContent"),'Network Member');
  assert.equal(await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-author').getAttribute('href')"),'/users/profile.html?id=1');

  await evaluate("document.querySelector('#channel-messages').scrollTop = 0; document.querySelector('#channel-messages').dispatchEvent(new Event('scroll'))");
  await waitFor("document.querySelectorAll('#channel-messages .message-bubble').length === 25");
  assert.equal(await evaluate("document.querySelector('#channel-messages .message-row:first-child .message-bubble .message-text').textContent.trim()"), "Message 1");
  const olderRequests = observed.filter(item => item.path === '/messages/channels' && item.query.includes('page=2')).length;
  await evaluate("document.querySelector('#channel-messages').scrollTop = 0; document.querySelector('#channel-messages').dispatchEvent(new Event('scroll'))");
  await sleep(300);
  assert.equal(observed.filter(item => item.path === '/messages/channels' && item.query.includes('page=2')).length, olderRequests);
  const channelLoadsBeforeSend = observed.filter(item => item.path === '/messages/channels').length;
  await evaluate("window.retainedChannelMessage = document.querySelector('#channel-messages .message-bubble')");
  await evaluate(`document.querySelector('#channel-form [name=content]').value='A channel reply'; document.querySelector('#channel-form').requestSubmit()`);
  await waitFor("document.querySelector('#channel-status').textContent === 'Message sent.'");
  assert.equal(observed.filter(item => item.path === '/messages/channels').length, channelLoadsBeforeSend);
  assert.equal(await evaluate("window.retainedChannelMessage === document.querySelector('#channel-messages .message-bubble')"), true, 'Sending must not blank or rebuild the history');

  assert.ok(observed.some(item => item.path === '/messages/new-message' && item.method === 'POST'));
  // Verify composer key handling; apply the textarea default after an allowed Shift+Enter.
  const channelSends = observed.filter(item => item.path === '/messages/new-message').length;
  await send('Emulation.setFocusEmulationEnabled', {enabled:true});
  await send('Page.bringToFront');
  await evaluate("document.querySelector('#channel-form textarea').focus()");
  await send('Input.insertText', {text:'**Keyboard message**'});
  assert.equal(await evaluate(`(() => {
    const area=document.querySelector('#channel-form textarea');
    const allowed=area.dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',shiftKey:true,bubbles:true,cancelable:true}));
    if(allowed){area.setRangeText('\\n',area.selectionStart,area.selectionEnd,'end');area.dispatchEvent(new InputEvent('input',{bubbles:true,inputType:'insertLineBreak'}));}
    return allowed;
  })()`),true);
  assert.equal(await evaluate("document.querySelector('#channel-form textarea').value"), '**Keyboard message**\n');
  await evaluate(`document.querySelector('#channel-form textarea').dispatchEvent(new KeyboardEvent('keydown', {key:'Enter',isComposing:true,bubbles:true,cancelable:true})); document.querySelector('#channel-form textarea').dispatchEvent(new KeyboardEvent('keydown', {key:'Enter',repeat:true,bubbles:true,cancelable:true}))`);
  assert.equal(observed.filter(item => item.path === '/messages/new-message').length, channelSends);
  await send('Input.insertText', {text:'[bad](javascript:alert(1)) <img src=x onerror=window.messageXSS=true>'});
  await evaluate("document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',bubbles:true,cancelable:true}))");
  await waitFor("document.querySelector('#channel-messages .message-row:last-child .message-bubble .markdown strong')?.textContent === 'Keyboard message'");
  assert.equal(observed.filter(item => item.path === '/messages/new-message').length, channelSends + 1);
  assert.equal(await evaluate("Boolean(document.querySelector('#channel-messages .message-text img, #channel-messages .message-text script, #channel-messages .message-text a[href^=javascript]')) || window.messageXSS === true"), false);
  await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-edit-button').click()");
  await waitFor("!document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-edit-form').hidden");
  await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-edit-actions .button-secondary').click()");
  assert.equal(await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-edit-form').hidden"),true);
  await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-edit-button').click()");
  await waitFor("!document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-edit-form').hidden");
  failMessageMutation=true;
  await evaluate("{const form=document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-edit-form');form.querySelector('textarea').value='**Edited channel message**';form.requestSubmit()}");
  await waitFor("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-action-status').dataset.kind === 'error'");
  assert.equal(await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-edit-form textarea').value"),'**Edited channel message**');
  await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-edit-form').requestSubmit()");
  await waitFor("document.querySelector('#channel-messages .message-row:last-child .message-bubble .markdown strong')?.textContent === 'Edited channel message'");
  const loadsBeforeMutation = observed.filter(item=>item.path==='/messages/channels').length;
  await evaluate(`{
    const form=document.querySelector('#channel-form');form.querySelector('textarea').value='Keep my caption';
    const transfer=new DataTransfer();transfer.items.add(new File(['image'], 'one.png', {type:'image/png'}));transfer.items.add(new File(['image'], 'two.png', {type:'image/png'}));
    const input=form.querySelector('[name=file]');input.files=transfer.files;input.dispatchEvent(new Event('change'));form.requestSubmit();
  }`);
  await waitFor("document.querySelectorAll('#channel-messages .message-row:last-child .message-bubble .message-remove-file').length === 2");
  await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-remove-file').click()");
  await waitFor("document.querySelectorAll('#channel-messages .message-row:last-child .message-bubble .message-remove-file').length === 1");
  assert.equal(await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-text').textContent.trim()"),'Keep my caption');
  await evaluate("window.confirm=()=>false;document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-delete-button').click()");
  assert.equal(await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-text').textContent.trim()"),'Keep my caption');
  await evaluate("window.confirm=()=>true;document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-delete-button').click()");
  await waitFor("document.querySelector('#channel-messages .message-row:last-child .message-bubble .markdown strong')?.textContent === 'Edited channel message'");
  assert.equal(observed.filter(item=>item.path==='/messages/channels').length,loadsBeforeMutation);
  await evaluate(`{
    const form=document.querySelector('#channel-form');form.querySelector('textarea').value='';
    const transfer=new DataTransfer();transfer.items.add(new File(['image'], 'only.png', {type:'image/png'}));
    const input=form.querySelector('[name=file]');input.files=transfer.files;input.dispatchEvent(new Event('change'));form.requestSubmit();
  }`);
  await waitFor("document.querySelectorAll('#channel-messages .message-row:last-child .message-bubble .message-remove-file').length === 1");
  await evaluate("document.querySelector('#channel-messages .message-row:last-child .message-bubble .message-remove-file').click()");
  await waitFor("document.querySelector('#channel-messages .message-row:last-child .message-bubble .markdown strong')?.textContent === 'Edited channel message'");

  const foreignMessage={...channelMessages[channelMessages.length-1],id:nextMessageID++,from_id:2,from_username:'adminuser',from_name:'Other member',content:'Moderate this message',files_ids:'',files_urls:'',files_types:''};
  channelMessages.push(foreignMessage);
  await route('/channels/index.html?channel-id=1','#channel-messages .message-row[data-own=false]');
  await waitFor(`Boolean(document.querySelector('[data-message-id="${foreignMessage.id}"] .message-delete-button'))`);
  assert.equal(await evaluate(`Boolean(document.querySelector('[data-message-id="${foreignMessage.id}"] .message-edit-button'))`),false);
  for(const width of [1440,390,320]) {
    await send('Emulation.setDeviceMetricsOverride',{width,height:1000,deviceScaleFactor:1,mobile:width<700});
    assert.equal(await evaluate(`(() => {
      return [...document.querySelectorAll('#channel-messages .message-row')].every(row=>{
        const avatar=row.querySelector('.message-avatar-link'),bubble=row.querySelector('.message-bubble');
        const a=avatar.getBoundingClientRect(),b=bubble.getBoundingClientRect(),r=row.getBoundingClientRect();
        return !bubble.contains(avatar) && (row.dataset.own==='true'?a.left>=b.right+7&&Math.abs(a.right-r.right)<2:a.right<=b.left-7&&Math.abs(a.left-r.left)<2);
      }) && document.documentElement.scrollWidth<=innerWidth;
    })()`),true,'Avatars sit outside, against the sender side');
    if(width===390) await screenshot('message-avatar-sides-mobile');
  }
  await send('Emulation.setDeviceMetricsOverride',{width:1440,height:1000,deviceScaleFactor:1,mobile:false});
  assert.equal(observed.filter(item=>item.path==='/uploads/avatar.png'&&item.token==='Bearer role-1').length,1,'Profile images share one session buffer');
  await evaluate(`window.confirm=()=>false;document.querySelector('[data-message-id="${foreignMessage.id}"] .message-delete-button').click()`);
  assert.ok(channelMessages.includes(foreignMessage));
  await evaluate(`window.confirm=()=>true;document.querySelector('[data-message-id="${foreignMessage.id}"] .message-delete-button').click()`);
  await waitFor(`!document.querySelector('[data-message-id="${foreignMessage.id}"]')`);
  await screenshot('channels-desktop');
  await evaluate("document.querySelector('#channel-add').click()");
  assert.equal(await evaluate("document.querySelector('#channel-editor').open"), true);
  await evaluate("document.querySelector('#channel-new-form [name=name]').value='design'; document.querySelector('#channel-new-form [name=description]').value='Design discussions'; document.querySelector('#channel-new-form').requestSubmit()");
  await waitFor("document.querySelector('#channel-status').textContent === 'Channel created.'");
  assert.equal(await evaluate("document.querySelector('#channel-chat-header strong').textContent"), 'design');
  await evaluate("document.querySelector('.channel-edit').click()");
  assert.equal(await evaluate("document.querySelector('#channel-new-form [name=description]').value"), 'Design discussions');
  failChannelSave = true;
  await evaluate("document.querySelector('#channel-new-form [name=name]').value='design-updates'; document.querySelector('#channel-new-form').requestSubmit()");
  await waitFor("document.querySelector('#channel-editor-status').dataset.kind === 'error'");
  assert.equal(await evaluate("document.querySelector('#channel-editor').open"), true);
  assert.equal(await evaluate("document.querySelector('#channel-new-form [name=name]').value"), 'design-updates');
  await evaluate("document.querySelector('#channel-new-form').requestSubmit()");
  await waitFor("document.querySelector('#channel-status').textContent === 'Channel updated.'");
  assert.equal(channels[1].name, 'design-updates');
  await evaluate("document.querySelector('#channel-filter').value='GENERAL'; document.querySelector('#channel-filter').dispatchEvent(new Event('input'))");
  assert.equal(await evaluate("document.querySelectorAll('#channel-list .conversation-row').length"), 1);
  await evaluate("document.querySelector('#channel-filter').value=''; document.querySelector('#channel-filter').dispatchEvent(new Event('input'))");
  await evaluate(`document.querySelector('#channel-form textarea').value='Keep this draft'; const transfer=new DataTransfer(); transfer.items.add(new File(['hello'], 'notes.txt', {type:'text/plain'})); const input=document.querySelector('#channel-form [name=file]'); input.files=transfer.files; input.dispatchEvent(new Event('change')); document.querySelector('[data-channel-id="1"]').click()`);
  await waitFor("document.querySelector('#channel-chat-header strong').textContent === 'general'");
  assert.equal(await evaluate("document.querySelector('#channel-form textarea').value"), '');
  await evaluate(`document.querySelector('[data-channel-id="2"]').click()`);
  await waitFor("document.querySelector('#channel-chat-header strong').textContent === 'design-updates'");
  assert.equal(await evaluate("document.querySelector('#channel-form textarea').value"), 'Keep this draft');
  assert.equal(await evaluate("document.querySelector('#channel-form [name=file]').files.length"), 1);
  await evaluate("document.querySelector('.composer-file button').click()");
  assert.equal(await evaluate("document.querySelector('#channel-form [name=file]').files.length"), 0);
  await send("Emulation.setDeviceMetricsOverride", {width:390,height:844,deviceScaleFactor:1,mobile:true});
  assert.equal(await evaluate("getComputedStyle(document.querySelector('.message-sidebar')).display"), 'none');
  assert.equal(await evaluate("document.documentElement.scrollWidth <= innerWidth"), true);
  await screenshot('channels-mobile');
  await evaluate("document.querySelector('.message-back').click()");
  assert.equal(await evaluate("getComputedStyle(document.querySelector('.message-panel')).display"), 'none');
  await screenshot('channels-list-mobile');
  for (const width of [320, 768]) {
    await send("Emulation.setDeviceMetricsOverride", {width,height:844,deviceScaleFactor:1,mobile:width === 320});
    assert.equal(await evaluate("document.documentElement.scrollWidth <= innerWidth"), true);
    await evaluate(`document.querySelector('[data-channel-id="2"]').click()`);
    await waitFor("document.querySelector('#channel-workspace').dataset.view === 'chat'");
    assert.equal(await evaluate("document.documentElement.scrollWidth <= innerWidth"), true);
  }

  await send("Emulation.setDeviceMetricsOverride", {width:1440,height:1000,deviceScaleFactor:1,mobile:false});
  await evaluate("document.querySelector('.channel-edit').click();window.confirm=()=>false;document.querySelector('#channel-editor-delete').click()");
  assert.equal(channels.length,2);
  await evaluate("window.confirm=()=>true;document.querySelector('#channel-editor-delete').click()");
  await waitFor("document.querySelector('#page-status').textContent === 'Channel deleted.'");
  assert.deepEqual(channels.map(item=>item.id),[1]);
  assert.equal(await evaluate("document.querySelector('#channel-form').hidden"),true);
  console.log('Checking DM password setup, encrypted history, profile settings and reset.');
  const keyInfoRequestsBeforeDMs=observed.filter(item=>item.path==='/users/key-info').length;
  rejectDMKeyInfoRequests=true;
  const devicePasswordA='!?a', devicePasswordB='!?b';
  await evaluate(`{window.originalInboxWebSocket=window.WebSocket;window.WebSocket=class extends EventTarget{constructor(){super();window.inboxTestSocket=this;}close(){}};}`);

  await route("/dms/index.html", "#dm-workspace");
  await waitFor("!document.querySelector('#dm-device-form').hidden");
  assert.equal(await evaluate("document.querySelectorAll('#dm-device-form input[type=password]').length"),1);
  await checkPasswordVisibility('#dm-device-form');
  assert.equal(await evaluate("document.querySelector('#dm-reset').textContent"),'Forgot your password?');
  await evaluate(`{const form=document.querySelector('#dm-device-form');form.querySelector('[name=password]').value=${JSON.stringify(devicePasswordA)};form.requestSubmit()}`);

  await waitFor("!document.querySelector('#dm-workspace').hidden");
  await waitFor("document.querySelector('#dm-conversations').textContent.includes('No conversations')");
  fixturePublicKey = serverKeys.get(1).public_key;
  const rawKeys = await evaluate(`(async()=>{
    const session=await import('/js/lib/crypto/session.js'),keys=await import('/js/lib/crypto/keys.js');
    const prepared={keys:session.getUnlocked(1)};
    return {privateKey:await keys.exportPrivateKey(prepared.keys.privateKey),accountKey:await keys.exportPasswordKey(prepared.keys.passwordKey)};
  })()`);
  const deviceCopyA = await evaluate("localStorage.getItem('kaiba.dm.device.1')");
  const serverCopyA = JSON.stringify(serverKeys.get(1));
  const keyUploads = observed.filter(item=>item.path==='/users/key-info'&&item.method==='PUT').length;
  assert.ok(deviceCopyA);
  const storedSecrets = await evaluate("JSON.stringify({local:{...localStorage},session:{...sessionStorage}})");
  for(const secret of [rawKeys.privateKey,rawKeys.accountKey,devicePasswordA]) assert.equal(storedSecrets.includes(secret),false,'Only the encrypted device copy may persist');
  assert.equal(await evaluate("Object.keys(sessionStorage).some(key=>key.startsWith('kaiba.e2e.'))"),false);

  await evaluate("document.querySelector('#dm-search-form [name=search]').value='admin'; document.querySelector('#dm-search-form').requestSubmit()");
  await waitFor("document.querySelectorAll('#dm-search-results .conversation-row').length === 2");
  await evaluate("document.querySelector('#dm-search-results .conversation-row').click()");
  await waitFor("!document.querySelector('#dm-form').hidden && document.querySelector('#dm-messages').textContent.includes('Say hello')");
  const dmLoadsBeforeSend = observed.filter(item => item.path === '/messages/dms').length;
  const inboxLoadsBeforeSend=observed.filter(item=>item.path==='/messages/talked-to').length;
  const dmMarkdown = '**Private Markdown**\n\n[unsafe](javascript:alert(1)) <script>window.messageXSS=true</script>\n\n' + codeFence + 'javascript\nconst value = 42;\n' + codeFence;
  await evaluate(`document.querySelector('#dm-form textarea').value=${JSON.stringify(dmMarkdown)}; document.querySelector('#dm-form textarea').focus()`);
  await evaluate("document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',bubbles:true,cancelable:true}))");
  await waitFor("document.querySelector('#dm-messages .markdown strong')?.textContent === 'Private Markdown'");
  assert.equal(directMessages.length, 1);
  assert.equal(observed.filter(item => item.path === '/messages/dms').length, dmLoadsBeforeSend);
  assert.equal(directMessages[0].content.includes('Private Markdown'), false, 'DM text reaches the API encrypted');
  assert.equal(await evaluate("Boolean(document.querySelector('#dm-messages .markdown script, #dm-messages .markdown [onerror], #dm-messages .markdown a[href^=javascript]')) || window.messageXSS === true"), false);
  assert.equal(await evaluate("Boolean(document.querySelector('#dm-messages .markdown pre code.hljs'))"), true);
  await evaluate("document.querySelector('#dm-messages .message-edit-button').click()");
  await waitFor("!document.querySelector('#dm-messages .message-edit-form').hidden");
  assert.equal(await evaluate("document.querySelector('#dm-messages .message-edit-form textarea').value"),dmMarkdown);
  await evaluate(`{const form=document.querySelector('#dm-messages .message-edit-form');form.querySelector('textarea').value=${JSON.stringify('**Private Markdown**\nUpdated in private')};form.requestSubmit()}`);
  await waitFor("document.querySelector('#dm-messages .message-text').textContent.includes('Updated in private')");
  assert.equal(directMessages[0].content.includes('Updated in private'),false);
  await waitFor("document.querySelector('#dm-conversations .conversation-preview')?.textContent.includes('Updated in private')");
  await evaluate(`window.inboxTestSocket.dispatchEvent(new MessageEvent('message',{data:${JSON.stringify(JSON.stringify({incoming_message:directMessages[0]}))}}))`);
  await evaluate(`window.inboxTestSocket.dispatchEvent(new MessageEvent('message',{data:${JSON.stringify(JSON.stringify({cipher_key:cipherKeys[0]}))}}))`);
  await sleep(150);
  assert.equal(observed.filter(item=>item.path==='/messages/talked-to').length,inboxLoadsBeforeSend,'Sending, echo and key events must not reload the inbox');
  assert.equal(await evaluate("document.querySelectorAll('#dm-conversations .conversation-row').length"),1);
  assert.equal(observed.filter(item=>item.path==='/uploads/avatar.png'&&item.token==='Bearer role-1').length,1);
  await evaluate("window.WebSocket=window.originalInboxWebSocket");

  await waitFor("document.querySelector('#dm-messages .message-avatar img')?.naturalWidth > 0");
  assert.equal(await evaluate("document.querySelector('#dm-messages .message-author-name').textContent"),'Network Member');
  await screenshot('dms-desktop');
  await send("Emulation.setDeviceMetricsOverride", {width:390,height:844,deviceScaleFactor:1,mobile:true});
  assert.equal(await evaluate("document.documentElement.scrollWidth <= innerWidth"), true);
  await screenshot('dms-mobile');
  await evaluate("document.querySelector('#dm-messages .message-edit-button').click()");
  await waitFor("!document.querySelector('#dm-messages .message-edit-form').hidden");
  assert.equal(await evaluate("document.documentElement.scrollWidth <= innerWidth"),true);
  await screenshot('dms-edit-mobile');
  await evaluate("document.querySelector('#dm-messages .message-edit-actions .button-secondary').click()");

  await evaluate("document.querySelector('.message-back').click()");
  assert.equal(await evaluate("getComputedStyle(document.querySelector('.message-panel')).display"), 'none');
  await send("Emulation.setDeviceMetricsOverride", {width:1440,height:1000,deviceScaleFactor:1,mobile:false});
  // A reload loses all in-memory account keys. The local vault must still open.
  await evaluate("import('/js/lib/crypto/session.js').then(m=>m.clearUnlocked())");
  const originalBackup = serverKeys.get(1).encrypted_private_key;
  serverKeys.get(1).encrypted_private_key = JSON.stringify({...JSON.parse(originalBackup),rewrapped:true});
  await route('/dms/index.html?user-id=2','#dm-unlock-form');
  await waitFor("Boolean(document.querySelector('#dm-unlock-form')) && !document.querySelector('#dm-unlock-form').hidden");
  await evaluate("window.confirm=()=>true");
  assert.equal(await evaluate("document.querySelector('#dm-workspace').hidden"),true);
  await checkPasswordVisibility('#dm-unlock-form');
  await evaluate("document.querySelector('#dm-unlock-form [name=password]').value='incorrect-device-password';document.querySelector('#dm-unlock-form').requestSubmit()");
  await waitFor("document.querySelector('#dm-unlock-status').textContent.includes('incorrect')");
  assert.equal(await evaluate("document.querySelector('#dm-device-form').hidden"),false);
  assert.equal(await evaluate("localStorage.getItem('kaiba.dm.device.1')"),deviceCopyA);
  await evaluate(`document.querySelector('#dm-device-form [name=password]').value=${JSON.stringify(devicePasswordA)};document.querySelector('#dm-device-form').requestSubmit()`);
  await waitFor("document.querySelector('#dm-messages .message-text')?.textContent.includes('Updated in private')");
  await evaluate("document.querySelector('#dm-lock').click()");
  await waitFor("!document.querySelector('#dm-unlock-form').hidden");
  assert.equal(await evaluate("import('/js/lib/crypto/session.js').then(m=>m.getUnlocked()===null)"),true);
  serverKeys.get(1).encrypted_private_key=originalBackup;
  await evaluate("import('/js/lib/crypto/account-keys.js').then(m=>m.prepareAccountKeys('password',"+JSON.stringify(serverKeys.get(1))+") )");
  await evaluate("localStorage.removeItem('kaiba.dm.device.1')");
  await route('/dms/index.html?user-id=2','#dm-unlock-form');
  await waitFor("!document.querySelector('#dm-unlock-form').hidden");
  await evaluate("document.querySelector('#dm-unlock-form [name=password]').value='password';document.querySelector('#dm-unlock-form').requestSubmit()");
  await waitFor("document.querySelector('#dm-unlock-status').textContent.includes('could not unlock')");
  assert.equal(await evaluate("document.querySelector('#dm-device-form').hidden"),false);
  await evaluate("document.querySelector('#dm-back-unlock').click()");
  await evaluate(`document.querySelector('#dm-unlock-form [name=password]').value=${JSON.stringify(devicePasswordA)};document.querySelector('#dm-unlock-form').requestSubmit()`);
  await waitFor("document.querySelector('#dm-messages .message-text')?.textContent.includes('Updated in private')");
  assert.equal(JSON.stringify(serverKeys.get(1)),serverCopyA,'Restoring a device preserves the backup');
  await route('/users/edit.html?id=2','#user-form');
  assert.equal(await evaluate("document.querySelector('#dm-password-form').hidden"),true);
  await route('/users/edit.html?id=1','#user-form');
  await waitFor("!document.querySelector('#dm-password-form').hidden");
  await checkPasswordVisibility('#dm-password-form','current_password');
  await checkPasswordVisibility('#dm-password-form');
  await checkPasswordVisibility('#password-form','new_password');
  const secretBeforeChange=JSON.stringify(cipherKeys);
  await evaluate(`{const form=document.querySelector('#dm-password-form');form.querySelector('[name=current_password]').value='incorrect';form.querySelector('[name=password]').value=${JSON.stringify(devicePasswordB)};form.querySelector('[name=confirmation]').value=${JSON.stringify(devicePasswordB)};form.requestSubmit()}`);
  await waitFor("document.querySelector('#dm-password-status').textContent.includes('incorrect')");
  assert.equal(JSON.stringify(cipherKeys),secretBeforeChange);
  assert.equal(JSON.stringify(serverKeys.get(1)),serverCopyA);
  await evaluate(`document.querySelector('#dm-password-form [name=current_password]').value=${JSON.stringify(devicePasswordA)};document.querySelector('#dm-password-form').requestSubmit()`);
  await waitFor("document.querySelector('#dm-password-status').textContent.includes('Message password updated')");
  assert.equal(JSON.stringify(serverKeys.get(1)),serverCopyA,'DM password changes keep the account key backup unchanged');
  assert.equal(serverKeys.get(1).public_key,JSON.parse(serverCopyA).public_key);
  assert.equal(observed.filter(item=>item.path==='/users/key-info'&&item.method==='PUT').length,keyUploads);
  assert.equal(observed.some(item=>item.raw.includes(devicePasswordA)||item.raw.includes(devicePasswordB)),false,'Message passwords never reach the API');
  assert.equal(await evaluate(`(async()=>{
    const keys=await import('/js/lib/crypto/keys.js');
    const vault=await import('/js/lib/crypto/device-vault.js');
    const info=${JSON.stringify(serverKeys.get(1))};
    const restored=await vault.unlockDeviceVault(1,${JSON.stringify(devicePasswordB)},info);
    const conversation=await import('/js/lib/crypto/conversation.js');
    const secret=await conversation.decryptWithPassword(${JSON.stringify(cipherKeys[0].encrypted_shared_secret)},restored.passwordKey);
    const text=await conversation.decryptMessage(${JSON.stringify(directMessages[0].content)},secret);
    let rejected=false;try{await vault.unlockDeviceVault(1,${JSON.stringify(devicePasswordA)},info)}catch{rejected=true}
    const account=await keys.unlockKeys('password',info);
    return rejected && text.includes('Updated in private') && await keys.exportPrivateKey(restored.privateKey)===await keys.exportPrivateKey(account.privateKey);
  })()`),true);
  await route('/users/index.html', '.user-card');
  assert.equal(await evaluate("Boolean(document.querySelector('.user-card a[href=\"/dms/index.html?user-id=1\"]'))"), false);
  await evaluate(`document.querySelector('.user-card a[href="/dms/index.html?user-id=2"]').click()`);
  await waitFor("location.search === '?user-id=2' && !document.querySelector('#dm-form')?.hidden && document.querySelector('#dm-chat-header small')?.textContent === '@adminuser'");
  await waitFor("document.querySelector('#dm-messages .markdown strong')?.textContent === 'Private Markdown'");
  await evaluate("document.querySelector('#dm-messages .message-delete-button').click()");
  await waitFor("document.querySelectorAll('#dm-messages .message-bubble').length === 0");
  assert.equal(directMessages.length,0);
  await evaluate("document.querySelector('#dm-lock').click()");
  await waitFor("!document.querySelector('#dm-unlock-form').hidden");
  const channelsBeforeReset=JSON.stringify(channelMessages);
  const recoveryStart = observed.length;
  await evaluate("document.querySelector('#dm-reset').click();document.querySelector('#dm-cancel-reset').click()");
  assert.equal(await evaluate("document.querySelector('#dm-reset-form').hidden"), true);
  assert.equal(observed.slice(recoveryStart).some(item=>item.path==='/messages/password/reset'), false);
  const recoveryPassword = 'replacement dm password';
  await evaluate(`{
    document.querySelector('#dm-reset').click();
    const form=document.querySelector('#dm-reset-form');
    form.elements.account_password.value='wrong';
    form.elements.password.value=${JSON.stringify(recoveryPassword)};
    form.elements.confirmation.value=${JSON.stringify(recoveryPassword)};
    form.requestSubmit();
  }`);
  await waitFor("document.querySelector('#dm-unlock-status').textContent === 'Password is not valid'");
  assert.equal(observed.slice(recoveryStart).some(item=>item.path==='/messages/password/reset'||item.path==='/public/unlog'), false);
  await evaluate("document.querySelector('#dm-reset-form [name=account_password]').value='password';document.querySelector('#dm-reset-form').requestSubmit()");
  await waitFor("!document.querySelector('#dm-workspace').hidden");
  assert.deepEqual(observed.slice(recoveryStart).filter(item=>['/public/login','/public/unlog','/messages/password/reset'].includes(item.path)).map(item=>item.path),
    ['/public/login','/public/login','/public/unlog','/messages/password/reset']);
  assert.equal(observed.slice(recoveryStart).some(item=>item.raw.includes(recoveryPassword)), false);
  assert.equal(cipherKeys.length,0);
  assert.equal(JSON.stringify(serverKeys.get(1)),serverCopyA,'Forgotten DM password must preserve account identity');
  assert.equal(JSON.stringify(channelMessages),channelsBeforeReset);
  assert.ok(await evaluate("localStorage.getItem('kaiba.dm.device.1')"));
  await evaluate("import('/js/lib/crypto/session.js').then(m=>m.clearUnlocked())");
  await route('/dms/index.html','#dm-unlock-form');
  await waitFor("!document.querySelector('#dm-unlock-form').hidden");
  await evaluate(`{
    const form=document.querySelector('#dm-unlock-form');
    form.elements.password.value=${JSON.stringify(recoveryPassword)};
    form.requestSubmit();
  }`);
  await waitFor("!document.querySelector('#dm-workspace').hidden");
  assert.equal(await evaluate("Boolean(document.querySelector('#dm-legacy'))"),false);
  assert.equal(observed.filter(item=>item.path==='/users/key-info').length,keyInfoRequestsBeforeDMs,'DM entry, setup, unlock, password change and reset must make zero key-info requests');
  rejectDMKeyInfoRequests=false;
  await route('/users/profile.html?id=2', '#profile h1');
  assert.equal(await evaluate("document.querySelector('#profile .profile-actions a[href^=\"/dms/\"]').getAttribute('href')"), '/dms/index.html?user-id=2');
  await evaluate(`{
    window.originalChatWebSocket=window.WebSocket;
    window.WebSocket=class extends EventTarget {constructor(){super();window.testChatSocket=this;}close(){}};
  }`);
  await route('/channels/index.html?channel-id=1','#channel-messages .message-bubble');
  const remoteMessage = {...channelMessages[channelMessages.length-1],content:'**Changed in another tab**',event:'updated'};
  await evaluate(`window.testChatSocket.dispatchEvent(new MessageEvent('message',{data:${JSON.stringify(JSON.stringify(remoteMessage))}}))`);
  await waitFor(`document.querySelector('[data-message-id="${remoteMessage.id}"] .markdown strong')?.textContent === 'Changed in another tab'`);
  await evaluate(`window.testChatSocket.dispatchEvent(new MessageEvent('message',{data:${JSON.stringify(JSON.stringify({...remoteMessage,event:'deleted'}))}}))`);
  assert.equal(await evaluate(`Boolean(document.querySelector('[data-message-id="${remoteMessage.id}"]'))`),false);
  await evaluate("window.WebSocket=window.originalChatWebSocket");
  await route('/users/edit.html?id=3', '#password-form');
  await waitFor("!document.querySelector('#password-form').hidden");
  await evaluate(`document.querySelector('#password-form [name=new_password]').value='new-password'; document.querySelector('#password-form [name=confirmation]').value='new-password'; document.querySelector('#password-form').requestSubmit()`);
  await waitFor("document.querySelector('#password-status').textContent === 'Password changed.'");
  assert.ok(observed.some(item => item.path === '/users/password-change' && item.token === 'Bearer role-1' && item.proof && JSON.parse(item.raw).user_id === 3));
  await route("/music/index.html", ".music-card");
  await waitFor("document.querySelector('.music-card img')?.complete");
  await waitFor("document.querySelector('.brand-mark').naturalWidth > 0");
  assert.equal(await evaluate(`(async () => {
    const icons = [...document.querySelectorAll('.icon')];
    for (const icon of icons) {
      const mask = getComputedStyle(icon).maskImage;
      const url = mask.match(/url\\(["']?(.*?)["']?\\)/)?.[1];
      if (!url || !url.includes('/svgs/')) return false;
      const image = new Image();
      image.src = url;
      await image.decode();
    }
    return icons.length > 0;
  })()`), true);
  await screenshot("music-desktop");
  const musicBackground = await evaluate("document.body.style.getPropertyValue('--section-background')");
  assert.notEqual(musicBackground,loginBackground);
  await evaluate("document.querySelector('#publish-music-toggle').click()");
  assert.equal(await evaluate("document.querySelector('#publish-music-panel').hidden"), false);
  await evaluate(String.raw`{
    const form = document.querySelector('#publish-music-form');
    form.querySelector('[name=original_url]').value='https://example.com/new-track';
    form.querySelector('[name=title]').value='My new track';
    form.querySelector('[name=subtitle]').value='Shared with friends';
    form.querySelector('[name=description]').value='A **new** track.';
    form.querySelector('[name=categories]').value=Array.from({length:11}, (_, index) => 'Category ' + index).join(',');
    form.requestSubmit();
  }`);
  await waitFor("document.querySelector('#publish-music-status').textContent.includes('up to 10')");
  assert.equal(observed.filter((item) => item.path === '/music/new').length, 0);
  await evaluate(String.raw`{
    const form = document.querySelector('#publish-music-form');
    form.querySelector('[name=original_url]').value='https://example.com/fail';
    form.querySelector('[name=categories]').value='Electronic, Ambient, Electronic';
    form.querySelector('[name=keywords]').value='night, friends';
    form.requestSubmit();
  }`);
  await waitFor("document.querySelector('#publish-music-form').getAttribute('aria-busy') === 'true'");
  assert.equal(await evaluate("document.querySelector('#publish-music-form button[type=submit]').disabled"), true);
  await waitFor("document.querySelector('#publish-music-status').textContent.includes('could not be downloaded')");
  assert.equal(await evaluate("document.querySelector('#publish-music-form [name=title]').value"), 'My new track');
  assert.equal(await evaluate("document.querySelector('#publish-music-form button[type=submit]').disabled"), false);
  await evaluate(`document.querySelector('#publish-music-form [name=original_url]').value='https://example.com/new-track'; document.querySelector('#publish-music-form').requestSubmit()`);
  await waitFor("location.pathname === '/music/comments.html' && location.search === '?id=2' && document.querySelector('#music-detail h1')?.textContent === 'My new track'");
  assert.deepEqual(await evaluate(`(() => {
    const source = document.querySelector('.track-source a');
    return { text: source.textContent, href: source.href, target: source.target, rel: source.rel };
  })()`), {
    text: 'https://example.com/new-track',
    href: 'https://example.com/new-track',
    target: '_blank',
    rel: 'noopener noreferrer',
  });
  const publication = observed.filter((item) => item.path === '/music/new').at(-1);
  assert.equal(publication.token, 'Bearer role-1');
  assert.deepEqual(JSON.parse(publication.raw), {
    original_url: 'https://example.com/new-track',
    title: 'My new track',
    subtitle: 'Shared with friends',
    description: 'A **new** track.',
    categories: ['Electronic', 'Ambient'],
    keywords: ['night', 'friends'],
  });
  await route('/music/index.html', '.music-card');
  await waitFor("document.querySelectorAll('.music-card').length === 2");
  await evaluate("document.querySelector('.music-card button').click()");
  await waitFor("document.querySelector('#audio-player').currentTime > 0");
  assert.equal(await evaluate('location.pathname'), '/music/index.html');
  await evaluate("window.savedPlayer = document.querySelector('#audio-player')");
  await route("/posts/individual.html?id=1", "#post-detail .markdown strong");
  assert.equal(await evaluate('window.hljs.versionString'), '11.12.0');
  assert.equal(await evaluate("Boolean(document.querySelector('#post-detail pre code.language-javascript.hljs .hljs-keyword'))"), true);
  assert.equal(await evaluate("document.querySelector('#post-detail code.language-javascript').textContent"), javascriptExample);
  assert.equal(await evaluate("document.querySelector('#post-detail code.language-html').textContent"), htmlExample);
  assert.equal(await evaluate("document.querySelector('#post-detail code.language-not-a-language').textContent"), unknownExample);
  assert.equal(await evaluate("document.querySelector('#post-detail code.language-not-a-language').classList.contains('hljs')"), false);
  assert.equal(await evaluate("document.querySelectorAll('#post-detail pre code.hljs').length"), 3);
  assert.equal(await evaluate("document.querySelector('#post-detail .markdown > p:last-child code').textContent"), 'plain <code> &lt;literal&gt;');
  assert.equal(await evaluate("Boolean(document.querySelector('#post-detail .markdown > p:last-child code.hljs')) || window.codeXSS === true"), false);
  assert.equal(await evaluate("getComputedStyle(document.querySelector('#post-detail .hljs-keyword')).color !== getComputedStyle(document.querySelector('#post-detail pre code')).color"), true);
  await waitFor("document.querySelector('.post-background img')?.naturalWidth > 0");
  assert.equal(await evaluate(`(() => {
    const background = document.querySelector('.post-background');
    const style = getComputedStyle(background);
    const bounds = background.getBoundingClientRect();
    return style.position === 'fixed' && Number(style.zIndex) < 0 && style.pointerEvents === 'none'
      && bounds.width === document.documentElement.clientWidth && bounds.height === innerHeight
      && !document.querySelector('.post-hero');
  })()`), true);
  await screenshot('post-desktop');
  await send('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: true });
  assert.equal(await evaluate("document.querySelector('.post-background').getBoundingClientRect().width === document.documentElement.clientWidth && document.documentElement.scrollWidth <= innerWidth"), true);
  await screenshot('post-mobile');
  await send('Emulation.setDeviceMetricsOverride', { width: 1440, height: 1000, deviceScaleFactor: 1, mobile: false });
  assert.equal(await evaluate("window.savedPlayer === document.querySelector('#audio-player') && !window.savedPlayer.paused"), true);
  assert.equal(await evaluate("Boolean(document.querySelector('#post-detail .markdown script, #post-detail .markdown img, #post-detail .markdown [onerror], #post-detail .markdown a[href^=\"javascript:\"]'))"), false);
  assert.equal(await evaluate("document.querySelector('#post-detail .markdown').textContent.includes('<img src=x onerror=window.xss=true>')"), true);
  assert.equal(await evaluate("window.xss === true"), false);
  await waitFor("document.querySelectorAll('.comment').length === 1");
  assert.equal(await evaluate("Boolean(document.querySelector('.comment pre code.language-python.hljs .hljs-built_in'))"), true);
  await evaluate(`document.querySelector('[name=content]').value='**A new reply**'; document.querySelector('#comment-form').requestSubmit()`);
  await waitFor("document.querySelectorAll('.comment').length === 2");
  assert.equal(await evaluate("document.querySelector('.comment:last-child strong').textContent"), "A new reply");
  // Create and update a post with multipart fields and a thumbnail.
  await route('/posts/index.html', 'a[href="/posts/edit.html"]');
  assert.equal(await evaluate("Boolean(document.querySelector('.post-background'))"), false);
  await evaluate("document.querySelector('a[href=\"/posts/edit.html\"]').click()");
  await waitFor("document.querySelector('#post-form')?.hidden === false");
  await evaluate(String.raw`{
    const form = document.querySelector('#post-form');
    form.querySelector('[name=title]').value='Fail saving';
    form.querySelector('[name=content]').value='# New note\n\nHello **friends**.';
    form.querySelector('[name=categories]').value='Notes, Sharing, Notes';
    form.querySelector('[name=keywords]').value='friends, test';
    const bytes = Uint8Array.from(atob('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jU1sAAAAASUVORK5CYII='), character => character.charCodeAt(0));
    const transfer = new DataTransfer();
    transfer.items.add(new File([bytes], 'cover.png', {type:'image/png'}));
    form.querySelector('[name=thumbnail]').files=transfer.files;
    document.querySelector('#post-preview-section').open=true;
    form.querySelector('[name=content]').value+='\n\n'+String.fromCharCode(96).repeat(3)+'javascript\nconst preview = 42;\n'+String.fromCharCode(96).repeat(3);
    form.requestSubmit();
  }`);
  await waitFor("Boolean(document.querySelector('#post-preview pre code.hljs .hljs-keyword'))");
  await waitFor("document.querySelector('#post-form-status').textContent.includes('could not be saved')");
  assert.equal(await evaluate("document.querySelector('#post-form [name=content]').value.includes('**friends**')"), true);
  await evaluate("document.querySelector('#post-form [name=title]').value='Published post'; document.querySelector('#post-form').requestSubmit()");
  await waitFor("document.querySelector('#post-detail h1')?.textContent === 'Published post'");
  assert.equal(await evaluate("Boolean(document.querySelector('#post-detail pre code.hljs .hljs-keyword'))"), true);
  const newPostID = Number(new URL(await evaluate('location.href')).searchParams.get('id'));
  const newPost = posts.find((entry) => entry.id === newPostID);
  const thumbnailBeforeEdit = newPost.thumbnail_url;
  assert.equal(observed.filter((entry) => entry.path === '/posts/new').at(-1).token, 'Bearer role-1');
  assert.deepEqual(observed.filter((entry) => entry.path === '/posts/new').at(-1).form.categories, ['Notes', 'Sharing']);
  await evaluate("document.querySelector('[data-edit-content=post]').click()");
  await waitFor("document.querySelector('#post-form')?.hidden === false");
  assert.equal(await evaluate("document.querySelector('#post-form [name=content]').value.includes('**friends**')"), true);
  await evaluate("document.querySelector('#post-form [name=title]').value='Updated post'; document.querySelector('#post-form').requestSubmit()");
  await waitFor("document.querySelector('#post-detail h1')?.textContent === 'Updated post'");
  assert.equal(newPost.thumbnail_url, thumbnailBeforeEdit);
  await evaluate("window.confirm = () => false");
  await evaluate("document.querySelector('[data-delete-content=post]').click()");
  assert.ok(posts.includes(newPost));
  await evaluate("window.confirm = () => true");
  await evaluate("document.querySelector('[data-delete-content=post]').click()");
  await waitFor("location.pathname === '/posts/index.html'");
  assert.equal(posts.some((entry) => entry.id === newPostID), false);
  await route('/posts/individual.html?id=13', '#post-detail .markdown');
  assert.equal(await evaluate("Boolean(document.querySelector('.post-background'))"), false);
  // Update metadata, then delete a playing track.
  await route('/music/comments.html?id=2', '[data-edit-content=track]');
  await evaluate("document.querySelector('[data-edit-content=track]').click()");
  await waitFor("document.querySelector('#music-edit-form')?.hidden === false");
  assert.equal(await evaluate("document.querySelector('#music-edit-form [name=original_url]').readOnly"), true);
  await evaluate("document.querySelector('#music-edit-form [name=title]').value='Updated track'; document.querySelector('#music-edit-form').requestSubmit()");
  await waitFor("document.querySelector('#music-detail h1')?.textContent === 'Updated track'");
  await evaluate("document.querySelector('#music-detail .button').click()");
  await waitFor("document.querySelector('#player-title').textContent === 'Updated track' && !document.querySelector('#audio-player').paused");
  await evaluate("document.querySelector('[data-delete-content=track]').click()");
  await waitFor("location.pathname === '/music/index.html'");
  assert.equal(tracks.some((entry) => entry.id === 2), false);
  assert.equal(await evaluate("document.querySelector('#player').hidden"), true);
  // The loaded search list plays first; only its end fetches the next page.
  await waitFor("Boolean(document.querySelector('.music-card'))");
  await evaluate("document.querySelector('#search-form [name=search_title]').value='queue'; document.querySelector('#search-form').requestSubmit()");
  await waitFor("document.querySelectorAll('.music-card').length === 18");
  assert.equal(observed.filter((entry) => entry.path === '/music/search' && entry.query.includes('search_title=queue') && entry.query.includes('page=2')).length, 0);
  await evaluate("document.querySelector('.music-card button').click()");
  await waitFor("document.querySelector('#player-title').textContent === 'Queued track 1' && !document.querySelector('#player-next').disabled");
  await evaluate("document.querySelector('#player-queue-toggle').click()");
  assert.equal(await evaluate("document.querySelector('#player-queue').hidden"), false);
  assert.equal(await evaluate("document.querySelectorAll('#player-queue-list .queue-track').length"), 17);
  assert.equal(await evaluate("document.querySelector('#player-queue-list .queue-track strong').textContent"), 'Queued track 2');
  assert.equal(observed.filter((entry) => entry.path === '/music/search' && entry.query.includes('search_title=queue') && entry.query.includes('page=2')).length, 0);
  await screenshot('queue-desktop');
  await evaluate("document.querySelector('#player-next').click(); document.querySelector('#player-next').click()");
  await waitFor("document.querySelector('#player-title').textContent === 'Queued track 2' && !document.querySelector('#player-next').disabled");
  assert.equal(await evaluate("document.querySelector('#player-queue-current').textContent"), 'Queued track 2');
  assert.equal(await evaluate("document.querySelector('#player-queue-list .queue-track strong').textContent"), 'Queued track 3');
  await evaluate("document.querySelector('#player-queue-list [data-track-id=\"103\"]').click()");
  await waitFor("document.querySelector('#player-title').textContent === 'Queued track 4' && !document.querySelector('#player-next').disabled");
  assert.equal(await evaluate("document.querySelector('#player-queue-list .queue-track strong').textContent"), 'Queued track 5');
  await evaluate("document.querySelector('#player-queue-close').click()");
  assert.equal(await evaluate("document.querySelector('#player-queue-toggle').getAttribute('aria-expanded')"), 'false');
  await evaluate("document.querySelectorAll('.music-card')[17].querySelector('button').click()");
  await waitFor("document.querySelector('#player-title').textContent === 'Queued track 18' && !document.querySelector('#player-next').disabled");
  await evaluate("document.querySelector('#player-next').click()");
  await waitFor("document.querySelector('#player-title').textContent === 'Queued track 19'");
  assert.equal(observed.filter((entry) => entry.path === '/music/search' && entry.query.includes('search_title=queue') && entry.query.includes('page=2')).length, 1);
  await waitFor("!document.querySelector('#player-next').disabled");
  await evaluate("document.querySelector('#audio-player').dispatchEvent(new Event('ended'))");
  await waitFor("document.querySelector('#player-title').textContent === 'Queued track 1'");
  await evaluate("document.querySelectorAll('.music-card')[17].querySelector('button').click()");
  await waitFor("document.querySelector('#player-title').textContent === 'Queued track 18'");
  await waitFor("!document.querySelector('#player-next').disabled");
  await evaluate("document.querySelector('#audio-player').dispatchEvent(new Event('ended'))");
  await waitFor("document.querySelector('#player-title').textContent === 'Queued track 19'");
  assert.equal(observed.filter((entry) => entry.path === '/music/search' && entry.query.includes('search_title=queue') && entry.query.includes('page=2')).length, 1);
  await waitFor("!document.querySelector('#player-next').disabled");
  await evaluate("document.querySelector('#player-next').click()");
  await waitFor("document.querySelector('#player-title').textContent === 'Queued track 1' && !document.querySelector('#player-next').disabled");
  await evaluate("document.querySelector('#player-queue-toggle').click()");
  assert.equal(await evaluate("document.querySelectorAll('#player-queue-list .queue-track').length"), 18);
  assert.equal(await evaluate("document.querySelector('#player-queue-list .queue-track strong').textContent"), 'Queued track 2');
  await evaluate("document.querySelector('#player-queue-close').click()");
  await evaluate("window.queuePlayer=document.querySelector('#audio-player'); document.querySelector('#player-track-link').click()");
  await waitFor("location.pathname === '/music/comments.html' && location.hash === '#discussion' && Boolean(document.querySelector('#comments-list .comment'))");
  assert.equal(await evaluate("window.queuePlayer === document.querySelector('#audio-player') && !window.queuePlayer.paused"), true);
  // Playlist playback uses its own list, and loops after its last entry.
  await route('/music/index.html', '.music-card');
  await evaluate("document.querySelector('[name=playlist_id]').value='7'; document.querySelector('[name=playlist_id]').dispatchEvent(new Event('change'))");
  await waitFor("document.querySelectorAll('.music-card').length === 2");
  await evaluate("document.querySelectorAll('.music-card')[1].querySelector('button').click()");
  await waitFor("document.querySelector('#player-title').textContent === 'Playlist last track'");
  await waitFor("!document.querySelector('#player-next').disabled");
  await evaluate("document.querySelector('#audio-player').dispatchEvent(new Event('ended'))");
  await waitFor("document.querySelector('#player-title').textContent === 'Night signal'");
  await route("/password-requests/index.html", ".request-row");
  assert.equal(await evaluate("document.querySelector('[data-superadmin]').hidden"), false);
  await route("/users/index.html", ".user-card");
  assert.equal(await evaluate("document.querySelector('#create-user-link').hidden"), false);
  await route("/users/edit.html?new=true", "#user-form");
  await waitFor("document.querySelector('#editor-title').textContent === 'Add a member'");
  assert.equal(await evaluate("document.querySelector('[name=role_id]').disabled"), false);
  await route("/music/index.html", ".music-card");
  await evaluate(`document.querySelector('[name=search_title]').value='empty'; document.querySelector('#search-form').requestSubmit()`);
  await waitFor("document.querySelector('[data-results-status]').textContent.includes('Nothing found')");
  await route('/catkeys/index.html', '[data-delete-catkey]');
  await evaluate("window.confirm=()=>false; document.querySelector('[data-delete-catkey=\"2\"]').click()");
  assert.equal(catkeys.length, 2);
  await evaluate("window.confirm=()=>true; document.querySelector('[data-delete-catkey=\"2\"]').click()");
  await waitFor("!document.querySelector('[data-delete-catkey=\"2\"]')");
  assert.equal(catkeys.length, 1);
  assert.ok(observed.some((item) => item.path === '/catkeys/' && item.method === 'DELETE' && item.token === 'Bearer role-1'));
  await route('/playlists/index.html','.post-card');
  const playlistBackground=await evaluate("document.body.style.getPropertyValue('--section-background')");
  await route('/playlists/edit.html','#playlist-form');
  await waitFor("!document.querySelector('#playlist-form').hidden");
  assert.equal(await evaluate("document.body.style.getPropertyValue('--section-background')"),playlistBackground);
  await evaluate(String.raw`{
    const form=document.querySelector('#playlist-form');
    form.querySelector('[name=name]').value='Night friends';
    form.querySelector('[name=description]').value='Music for our friends';
    form.querySelector('[name=categories]').value='Ambient';
    form.querySelector('[name=keywords]').value='night, friends';
    form.requestSubmit();
  }`);
  await waitFor("document.querySelector('#playlist-detail h1')?.textContent==='Night friends'");
  const createdPlaylistID=Number(new URL(await evaluate('location.href')).searchParams.get('id'));
  await route('/playlists/tracks.html?id='+createdPlaylistID,'[data-add-member]');
  await evaluate("document.querySelector('[data-add-member=\"1\"]').click()");
  await waitFor("document.querySelector('[data-add-member=\"1\"]').textContent==='Already added'");
  await route('/playlists/individual.html?id='+createdPlaylistID,'[data-remove-member]');
  assert.equal(await evaluate("document.body.style.getPropertyValue('--section-background')"),playlistBackground);
  await evaluate("document.querySelector('[data-remove-member]').click()");
  await waitFor("!document.querySelector('[data-remove-member]')");
  assert.ok(tracks.some(item=>item.id===1));
  await route('/playlists/edit.html?id='+createdPlaylistID,'#playlist-form');
  await waitFor("!document.querySelector('#playlist-form').hidden");
  await evaluate("document.querySelector('#playlist-form [name=name]').value='Updated playlist'; document.querySelector('#playlist-form').requestSubmit()");
  await waitFor("document.querySelector('#playlist-detail h1')?.textContent==='Updated playlist'");
  // Check the enum's admin permissions separately from superadmin and normal.
  await evaluate("localStorage.setItem('kaiba.token','role-2')");
  await route("/users/index.html", ".user-card");
  assert.equal(await evaluate("!document.querySelector('[data-admin]').hidden && document.querySelector('[data-superadmin]').hidden && !document.querySelector('#create-user-link').hidden"), true);
  await route("/users/edit.html?new=true", "#user-form");
  await waitFor("document.querySelector('#editor-title').textContent === 'Add a member'");
  assert.equal(await evaluate("document.querySelector('[name=role_id]').disabled && document.querySelector('[name=role_id]').value === '3'"), true);
  await evaluate(`document.querySelector('[name=name]').value='New Member'; document.querySelector('[name=username]').value='newmember'; document.querySelector('[name=password]').value='password'; document.querySelector('#user-form').requestSubmit()`);
  await waitFor("location.pathname === '/users/profile.html' && location.search === '?id=4'");
  assert.ok(observed.some((item) => item.path === "/users/new-user" && item.method === "POST" && item.token === "Bearer role-2" && /name="role_id"\r\n\r\n3/.test(item.raw)));
  // Admins manage normal authors, themselves and orphaned content, not peers or superadmins.
  for (const [id, allowed] of [[10, true], [11, true], [12, false], [1, false], [13, true]]) {
    for (const [section, selector, kind] of [['posts/individual', '#post-detail .markdown', 'post'], ['music/comments', '#music-detail h1', 'track']]) {
      await route('/' + section + '.html?id=' + id, selector);
      await sleep(100);
      assert.equal(await evaluate('Boolean(document.querySelector("[data-edit-content=' + kind + ']"))'), allowed);
      assert.equal(await evaluate('Boolean(document.querySelector("[data-delete-content=' + kind + ']"))'), allowed);
    }
  }
  await route('/catkeys/index.html', '#catkey-list .data-row');
  assert.equal(await evaluate("Boolean(document.querySelector('[data-delete-catkey]'))"), false);
  await route('/playlists/individual.html?id=9','#playlist-detail h1');
  assert.ok(await evaluate("Boolean(document.querySelector('a[href=\"/playlists/edit.html?id=9\"]'))"));
  assert.equal(await evaluate("Boolean(document.querySelector('a[href=\"/playlists/tracks.html?id=9\"]'))"),false);
  await route('/playlists/tracks.html?id=9','#search-form');
  await waitFor("document.querySelector('#page-status').textContent.includes('Only the owner')");
  assert.equal(await evaluate("document.querySelector('#search-form').hidden"),true);
  // Switch roles through the normal session refresh path.
  await evaluate("localStorage.setItem('kaiba.token','role-3')");
  await route("/users/index.html", ".user-card");
  assert.equal(await evaluate("document.querySelector('[data-admin]').hidden && document.querySelector('[data-superadmin]').hidden && document.querySelector('#create-user-link').hidden"), true);
  await waitFor("document.querySelector('[data-notification-count]').textContent === '1'");
  await route("/users/edit.html?id=1", "#user-form");
  await waitFor("document.querySelector('#page-status').textContent.includes('permission')");
  assert.equal(await evaluate("document.querySelector('#user-form').hidden"), true);
  for (const [id, allowed] of [[10, true], [1, false], [13, false]]) {
    for (const [section, selector, kind] of [['posts/individual', '#post-detail .markdown', 'post'], ['music/comments', '#music-detail h1', 'track']]) {
      await route('/' + section + '.html?id=' + id, selector);
      await sleep(100);
      assert.equal(await evaluate('Boolean(document.querySelector("[data-edit-content=' + kind + ']"))'), allowed);
    }
  }
  await route('/playlists/edit.html?id=7','#playlist-form');
  await waitFor("document.querySelector('#page-status').textContent.includes('permission')");
  assert.equal(await evaluate("document.querySelector('#playlist-form').hidden"),true);
  await route('/posts/edit.html?id=1', '#post-form');
  await waitFor("document.querySelector('#page-status').textContent.includes('permission')");
  assert.equal(await evaluate("document.querySelector('#post-form').hidden"), true);
  await route('/music/edit.html?id=1', '#music-edit-form');
  await waitFor("document.querySelector('#page-status').textContent.includes('permission')");
  assert.equal(await evaluate("document.querySelector('#music-edit-form').hidden"), true);
  await route("/music/index.html", ".music-card");
  await evaluate("document.querySelector('#publish-music-toggle').click()");
  assert.equal(await evaluate("document.querySelector('#publish-music-panel').hidden"), false);
  await evaluate("document.querySelector('#publish-music-cancel').click()");
  assert.equal(await evaluate("document.querySelector('#publish-music-panel').hidden"), true);
  await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 1, mobile: true });
  await route('/channels/index.html?channel-id=1', '#channel-chat-header strong');
  assert.equal(await evaluate("document.querySelector('#channel-add').hidden"), true);
  assert.equal(await evaluate("Boolean(document.querySelector('.channel-edit'))"), false);
  assert.equal(await evaluate("Boolean(document.querySelector('#channel-messages .message-edit-button, #channel-messages .message-delete-button, #channel-messages .message-remove-file'))"),false);
  await route('/users/index.html', '.user-card');
  await waitFor("document.querySelector('.user-card .avatar img')?.naturalWidth > 0 && document.querySelector('.user-card-banner img')?.naturalWidth > 0");
  await checkAvatarLayer();
  await screenshot('members-mobile');
  await route('/music/index.html', '.music-card');
  await evaluate("document.querySelector('#menu-toggle').click()");
  assert.equal(await evaluate("document.querySelector('#menu-toggle').getAttribute('aria-expanded')"), "true");
  assert.equal(await evaluate("document.querySelector('#sidebar').classList.contains('is-open')"), true);
  await evaluate("document.querySelector('#menu-backdrop').click()");
  assert.equal(await evaluate("document.documentElement.scrollWidth <= innerWidth"), true);
  await screenshot("music-mobile");
  await evaluate("document.querySelector('#player-queue-toggle').click()");
  assert.equal(await evaluate("document.querySelector('#player-queue').hidden"), false);
  assert.equal(await evaluate("document.querySelector('#player-queue').getBoundingClientRect().right <= innerWidth"), true);
  assert.equal(await evaluate("document.querySelector('#player-queue').getBoundingClientRect().left >= 0"), true);
  await screenshot('queue-mobile');
  await evaluate("document.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape'}))");
  assert.equal(await evaluate("document.querySelector('#player-queue').hidden"), true);

  await evaluate("document.querySelector('.mobile-notifications').click()");
  await waitFor("document.body.dataset.screen === 'notifications' && document.querySelectorAll('.notification-row').length === 1");
  assert.equal(await evaluate("document.documentElement.scrollWidth <= innerWidth"), true);
  await screenshot('notifications-mobile');
  await evaluate("document.querySelector('#notifications-mark-seen').click()");
  await waitFor("document.querySelector('#notifications-status').textContent === 'All notifications marked as seen.'");
  assert.equal(await evaluate("[...document.querySelectorAll('[data-notification-count]')].every(node => node.hidden)"), true);
  await evaluate("document.querySelector('#logout').click()");
  await waitFor("document.body.dataset.screen === 'login'");
  assert.equal(await evaluate("localStorage.getItem('kaiba.token')"), null);
  assert.equal(await evaluate("Object.keys(localStorage).some(key=>key.startsWith('kaiba.dm.device.'))"),false);
  assert.equal(await evaluate("Object.keys(sessionStorage).some(key=>key.startsWith('kaiba.e2e.'))"),false);
  assert.equal(await evaluate("document.querySelector('#player').hidden"), true);
  await screenshot("login-mobile");
  await evaluate("document.querySelector('.login-panel a[href=\"/password-reset/index.html\"]').click()");
  await waitFor("document.body.dataset.screen === 'password-reset' && Boolean(document.querySelector('#auth-form [name=confirmation]'))");
  await evaluate(`document.querySelector('[name=username]').value='normaluser'; document.querySelector('[name=password]').value='new-password'; document.querySelector('[name=confirmation]').value='different'; document.querySelector('#auth-form').requestSubmit()`);
  await waitFor("document.querySelector('#auth-status').textContent.includes('do not match')");
  await evaluate(`document.querySelector('[name=confirmation]').value='new-password'; document.querySelector('#auth-form').requestSubmit()`);
  await waitFor("document.querySelector('#auth-status').textContent.includes('Request sent')");
  assert.ok(observed.some(item => item.path === '/public/password-reset' && item.proof));
  assert.deepEqual([...new Set(observed.filter(item => item.path === '/proof-of-work/' && item.method === 'GET').map(item => Number(new URLSearchParams(item.query).get('intention'))))].sort(), [0, 1, 2]);
  assert.ok(observed.some((item) => item.path === "/music/track.wav" && item.token === "Bearer role-1"));
  assert.ok(observed.some((item) => item.path === "/uploads/avatar.png" && item.token === "Bearer role-1"));
  await route('/login/index.html','#auth-form');
  await evaluate("document.querySelector('#auth-form [name=username]').value='normaluser';document.querySelector('#auth-form [name=password]').value='password';document.querySelector('#auth-form').requestSubmit()");
  await waitFor("location.pathname==='/users/profile.html' && Boolean(document.querySelector('#profile h1'))");
  await waitFor("Boolean(document.querySelector('#logout'))");
  await evaluate(`localStorage.setItem('kaiba.dm.device.3',${JSON.stringify(deviceCopyA)})`);
  expireNextAuthenticatedRequest=true;
  await evaluate("import('/js/lib/api/users.js').then(m=>m.getKeyInfo()).catch(()=>null)");
  await waitFor("document.body.dataset.screen==='login' && localStorage.getItem('kaiba.token')===null");
  assert.equal(await evaluate("Object.keys(localStorage).some(key=>key.startsWith('kaiba.dm.device.'))"),false);
  assert.equal(await evaluate("import('/js/lib/crypto/session.js').then(m=>m.getUnlocked()===null&&m.getPreparedKeys(3)===null)"),true);
  assert.deepEqual(errors, [], "Uncaught browser exceptions");
  console.log("PASS: messaging (channel creation/editing, save failure/retry, role controls, filtering, attachment removal, per-conversation drafts, desktop/tablet/mobile layouts and DM navigation), notifications (counts, filters, pagination, discussion links, mark all seen, deletion, account isolation and mobile bell), proof of work (all intentions, fresh tokens, retries and cancellation), posts and music CRUD, role permission matrix, queued search/playlist playback, lazy next page, looping, manual next, interactive upcoming queue, player discussion links, login, recovery, role menus, user permissions, music publishing (validation, error recovery, authenticated payload and redirect), search, Markdown/XSS, replies, protected media, persistent playback, mobile layout and logout.");
  console.log("Screenshots: /tmp/kaiba-{login,music}-{desktop,mobile}.png");
} finally {
  socket?.close();
  chrome.kill("SIGTERM");
  server.closeAllConnections();
  server.close();
  if (chrome.exitCode === null) await Promise.race([new Promise((resolve) => chrome.once("exit", resolve)), sleep(5000)]);
  await rm(profileDir, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
}
