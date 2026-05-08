-- ---------------------------
-- Users table
-- ---------------------------
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    first_name TEXT,
    last_name TEXT,
    username TEXT,
    profile_picture TEXT,
    city TEXT,
    updated_at TIMESTAMP DEFAULT NOW()
);
-- ---------------------------
-- User bio table
-- ---------------------------
CREATE TABLE IF NOT EXISTS user_bio (
    user_id INT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    interests TEXT[],
    interest_music TEXT[],
    interest_food TEXT[],
    interest_sport TEXT[],
    about_me TEXT,
    looking_for TEXT,
    lifestyle TEXT,
    age INT CHECK (age >= 18 AND age <= 120),
    gender TEXT CHECK (gender IN ('Male','Female','Not specified')),
    locations TEXT,
    completed BOOLEAN NOT NULL DEFAULT FALSE,
    other_data JSONB
);

-- ---------------------------
-- Sessions table
-- ---------------------------
CREATE TABLE IF NOT EXISTS sessions (
    token TEXT PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP
);

-- ---------------------------
-- Connections table
-- ---------------------------

CREATE TABLE IF NOT EXISTS connections (
    id SERIAL PRIMARY KEY,
    requester_id INT REFERENCES users(id) ON DELETE CASCADE,
    receiver_id INT REFERENCES users(id) ON DELETE CASCADE,
    status TEXT CHECK(status IN ('pending','connected','dismissed')) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT NOW()
);

-- ---------------------------
-- Chats table
-- ---------------------------
CREATE TABLE IF NOT EXISTS chats (
    id SERIAL PRIMARY KEY,
    user1_id INT REFERENCES users(id) ON DELETE CASCADE,
    user2_id INT REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE(user1_id, user2_id),
    created_at TIMESTAMP DEFAULT NOW()
);

-- ---------------------------
-- Messages table     unread BOOLEAN DEFAULT TRUE, 
-- ---------------------------
CREATE TABLE IF NOT EXISTS messages (
    id SERIAL PRIMARY KEY,
    chat_id INT REFERENCES chats(id) ON DELETE CASCADE,
    sender_id INT REFERENCES users(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    delivered BOOLEAN DEFAULT FALSE,
    seen BOOLEAN DEFAULT FALSE
);
-- Rooms
CREATE TABLE IF NOT EXISTS rooms (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL
);

-- Room messages
CREATE TABLE IF NOT EXISTS room_messages (
    id SERIAL PRIMARY KEY,
    room_id INT NOT NULL REFERENCES rooms(id),
    sender_id INT NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL
);
-- ---------------------------
-- Count unread table So if your row had unread = 5 and you run an UPDATE without mentioning unread, it will remain 5.
-- ---------------------------

CREATE TABLE IF NOT EXISTS count_unread (
    id SERIAL PRIMARY KEY,
    chat_id INT REFERENCES chats(id) ON DELETE CASCADE,
    sender_id INT REFERENCES users(id) ON DELETE CASCADE,
    last_read_message_id INT DEFAULT 0,
    last_read_message_at TIMESTAMP DEFAULT NOW(),
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(chat_id, sender_id)
);

-- ---------------------------
-- Locations table     unread BOOLEAN DEFAULT TRUE, 
-- ---------------------------
CREATE TABLE IF NOT EXISTS locations (
    id SERIAL PRIMARY KEY,
    city TEXT NOT NULL,
    latitude FLOAT NOT NULL,
    longitude FLOAT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- ---------------------------
-- Dismiss recommendation table     unread BOOLEAN DEFAULT TRUE, 
-- ---------------------------
CREATE TABLE IF NOT EXISTS dismiss_recommendation (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    dismiss_user_id INT REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE (user_id, dismiss_user_id)
);

-- ---------------------------
--  recommendation table     unread BOOLEAN DEFAULT TRUE, 
-- ---------------------------
CREATE TABLE IF NOT EXISTS recommendation (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    recomment_user_id INT REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE (user_id, recomment_user_id)
);

-- ---------------------------
-- Photos table
-- ---------------------------
CREATE TABLE IF NOT EXISTS photos (
    id          SERIAL PRIMARY KEY,
    user_id     INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    url         TEXT NOT NULL,
    filename    TEXT NOT NULL,
    is_primary  BOOLEAN DEFAULT FALSE,
    order_index INT DEFAULT 0,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_one_primary_per_user
    ON photos(user_id) WHERE is_primary = TRUE;


-- ---------------------------
-- Indexes for performance
-- ---------------------------
CREATE INDEX IF NOT EXISTS idx_userbio_user ON user_bio(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_connections_requester ON connections(requester_id);
CREATE INDEX IF NOT EXISTS idx_connections_receiver ON connections(receiver_id);
CREATE INDEX IF NOT EXISTS idx_messages_chat ON messages(chat_id);
CREATE INDEX IF NOT EXISTS idx_messages_sender ON messages(sender_id);
CREATE INDEX IF NOT EXISTS idx_messages_chat_id_id ON messages(chat_id, id);
CREATE UNIQUE INDEX unique_connection_pair
ON connections (
    LEAST(requester_id, receiver_id),
    GREATEST(requester_id, receiver_id)
);
