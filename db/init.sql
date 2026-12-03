PRAGMA foreign_keys=ON;

CREATE TABLE IF NOT EXISTS roles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);
-- superadmin can do every action he wants, and can delete anyone
-- the admin can delete any admin
-- I can see everything And I can delete anyone
-- normal can suggest the creation of new users
INSERT INTO roles (name) VALUES ('superadmin'), ('admin'), ('normal') ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    role_id INTEGER NOT NULL,
    username VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,

    profile_picture_url TEXT DEFAULT NULL,
    profile_banner_url TEXT DEFAULT NULL,
    -- security things
    hashed_password VARCHAR(60) NOT NULL,
    valid_number INTEGER DEFAULT 0 NOT NULL,
    -- security
    added_by INTEGER,
    updated_by INTEGER,
    -- explains itself
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- this explains itself
    disabled_user BOOLEAN DEFAULT FALSE NOT NULL,
    disabled_at TIMESTAMP DEFAULT NULL,
    disabled_description VARCHAR(255) DEFAULT NULL,
    disabled_by INTEGER,
    last_login TIMESTAMP DEFAULT NULL,
    public_key TEXT,
    encrypted_private_key TEXT,
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    FOREIGN KEY (added_by) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (disabled_by) REFERENCES users(id) ON DELETE SET NULL
);
-- okay for the messages we will have to add something new
-- the private key is encrypted using the password of the user
-- the private key is generated from the client side
-- its sent and its updated
-- send the public key
-- when you want to talk to someone a cipher
CREATE TABLE IF NOT EXISTS dm_cipher_keys(
    ID int primary key AUTOINCREMENT
    from_id INT NOT NULL, -- the from id
    -- it gets the shared secret with its private key
    towards_id INT NOT NULL, 
    -- this just saves the cipher key
    cipher_key TEXT NOT NULL,
    -- this goes through AES(ss, password)
    encrypted_shared_secret TEXT NOT NULL,
    -- this is the guy that is going to be sending the message
    -- use the cipher key for messages that are directed towards the user
    FOREIGN KEY (from_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (towards_id) REFERENCES users(id) ON DELETE CASCADE,
    unique(from_ID, towards_id)
);

-- There is 2 types of messages
-- one is for groups and another one is for dms
-- the groups are public, they are just public channels
-- so i must create a table for channels
-- channels are not encrypted btw
CREATE TABLE IF NOT EXISTS channels(
    ID INTEGER PRIMARY KEY AUTOINCREMENT,
    created_by INT, 
    name VARCHAR(255) NOT NULL UNIQUE,
    description TEXT NOT NULL,
    channel_image_url VARCHAR(255),
    updated_by int,
    created_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL

);
-- now it comes the messages 
-- only searches are allowed on channels because WHY THE FUCK YOU WANT ALL THE MESSAGES!?
CREATE TABLE IF NOT EXISTS messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    from_id INT NOT NULL,
    -- the message can either be towards a channel
    -- or towards a user
    towards_id INT,
    to_channel INT,
    -- limit defined in validate golang tag max 1800 chars
    content TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (from_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (towards_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (to_channel) REFERENCES channels(id) ON DELETE CASCADE
);


-- I would like for the messages to have a separate list of files and other things
-- i would like for the people inside of the server to be able to send 
-- pdfs, images, videos and other things
-- the limit should be kept at 20mbs, maybe 100mbs
CREATE TABLE IF NOT EXISTS file_types (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);
INSERT INTO file_types(name) VALUES ('doc'), ('image'), ('video'), ('audio'), ('text') ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS messages_files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_url varchar(255) NOT NULL,
    file_type INT NOT NULL,
    message_id INT NOT NULL,
    FOREIGN KEY (message_id) REFERENCES messages(id) ON DELETE CASCADE,
    FOREIGN KEY (file_type) REFERENCES file_types(id) ON DELETE CASCADE
);


-- whenever you close a session it should store here the uuid of the generated jwt
CREATE TABLE IF NOT EXISTS banned_sessions (
    session VARCHAR(36) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- only admins and super admins can accept this
CREATE TABLE IF NOT EXISTS request_password_resets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER,
    hashed_password VARCHAR(60) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP DEFAULT (datetime('now', '+1 hour')),
    UNIQUE(user_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- this is for storing keywords and things that we could tag our things with
CREATE TABLE IF NOT EXISTS categories_or_keyword (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    is_keyword BOOL NOT NULL DEFAULT FALSE,
    content VARCHAR(255) NOT NULL,
    unique(content, is_keyword)
);

-- this could be used just for the music and it could also have a bunch of
CREATE TABLE IF NOT EXISTS music (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    -- just basic information that we could extract from the video :)_
    original_url TEXT NOT NULL UNIQUE,
    Music_url TEXT NOT NULL,
    Thumbnail_url TEXT NOT NULL,
    -- what if i can select the title of the song
    Title TEXT NOT NULL,
    Subtitle TEXT NOT NULL,
    Description TEXT NOT NULL,
  
    created_at TIMESTAMP not null DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP not null DEFAULT CURRENT_TIMESTAMP,

    created_by INT,
    updated_by INT,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL
);

-- songs can have multiple keywords
CREATE TABLE IF NOT EXISTS music_categories_or_keywords (
    music_id INT NOT NULL,
    category_or_keyword_id INT NOT NULL,
    FOREIGN KEY (music_id) REFERENCES music(id) ON DELETE CASCADE,
    FOREIGN KEY (category_or_keyword_id) REFERENCES categories_or_keyword(id) ON DELETE CASCADE,
    UNIQUE(music_id, category_or_keyword_id)
);
-- how it sounds and other things
-- shouldnt be updated
CREATE TABLE IF NOT EXISTS music_comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    content TEXT NOT NULL DEFAULT '',
    user_id INT,
    music_id INT NOT NULL,
    created_at TIMESTAMP NOT NULL default CURRENT_TIMESTAMP,
    FOREIGN KEY (music_id) REFERENCES music(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
);

-- TODO: Add playlist functionality later
CREATE TABLE IF NOT EXISTS playlist (
    ID INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    thumbnail_url VARCHAR(255),
    background_url VARCHAR(255),
    created_by INT,
    updated_by int,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL

);
-- i believe that i could just define one table which would
-- be having the id or anything which coul dbe called so it can be joined and managed in a
-- simple way, will experiment with that later
-- but for now i prefer to manage it in this way
CREATE TABLE IF NOT EXISTS playlist_categories_or_keywords (
    playlist_id INT NOT NULL,
    category_or_keyword_id INT NOT NULL,
    FOREIGN KEY (playlist_id) REFERENCES playlist(id) ON DELETE CASCADE,
    FOREIGN KEY (category_or_keyword_id) REFERENCES categories_or_keyword(id) ON DELETE CASCADE,
    UNIQUE(playlist_id, category_or_keyword_id)

);
-- making this now
CREATE TABLE IF NOT EXISTS playlist_music (
    music_id INT NOT NULL,
    playlist_id INT NOT NULL,
    FOREIGN KEY (music_id) REFERENCES music(id) ON DELETE CASCADE,
    FOREIGN KEY (playlist_id) REFERENCES playlist(id) ON DELETE CASCADE,
    unique(music_id,playlist_id)
);

/*
FUTURE IMPLEMMENTATION

-- used this to know the songs that have been listened before, this can be used to list it
CREATE TABLE IF NOT EXISTS already_listened (
    music_id INT NOT NULL,
    user_id INT NOT NULL,
    finished BOOLEAN NOT NULL DEFAULT FALSE,
    liked BOOLEAN  DEFAULT NULL,
    -- just save the second in which a person stopped here
    -- (the frontend will be AI generated)
    FOREIGN KEY (music_id) REFERENCES music(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE(music_id, user_id)
);


*/
CREATE TABLE IF NOT EXISTS posts (
    ID INTEGER PRIMARY KEY,
    Title TEXT NOT NULL,
    thumbnail_url TEXT,
    content TEXT NOT NULL,
    created_by INT,
    updated_by INT,
    created_at TIMESTAMP  DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP  DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL
);
--- might later add the possibility of adding things to playlist
CREATE TABLE IF NOT EXISTS posts_categories_keywords(
    post_id INT NOT NULL,
    category_or_keyword_id INT NOT NULL,
    FOREIGN KEY (post_id) REFERENCES posts(id) on delete CASCADE,
    FOREIGN KEY (category_or_keyword_id) REFERENCES categories_or_keyword(id) ON DELETE CASCADE,
    UNIQUE(post_id,category_or_keyword_id)
);
CREATE TABLE IF NOT EXISTS posts_comments (
    ID INTEGER PRIMARY KEY,
    user_id INT,
    post_id INT NOT NULL,
    content TEXT NOT NULL,
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS notifications(
    ID INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INT NOT NULL,
    content TEXT,
    redirect_to TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    Seen BOOLEAN NOT NULL DEFAULT FALSE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
/*
-- just a log to have
-- only last 10 days, only for superadmins and admins
CREATE TABLE IF NOT EXISTS movements (
    ID INTEGER PRIMARY KEY,
    made_by INT,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (made_by) REFERENCES users(id) ON DELETE SET NULL

);*/
-- rest are migration  stuff, which for now its not going to be necessary
