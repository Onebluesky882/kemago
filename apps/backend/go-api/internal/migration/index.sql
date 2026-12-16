-- Posts Feed
CREATE INDEX idx_posts_created_at
ON posts(created_at DESC);

-- Group Feed
CREATE INDEX idx_posts_group_created
ON posts(group_id, created_at DESC);

-- Comments
CREATE INDEX idx_comments_post_created
ON comments(post_id, created_at);

CREATE INDEX idx_comments_parent
ON comments(parent_id);

-- Reactions
CREATE INDEX idx_reactions_target
ON reactions(target_type, target_id);

CREATE UNIQUE INDEX idx_reactions_unique
ON reactions(user_id, target_type, target_id);

-- Stories
CREATE INDEX idx_stories_expires
ON stories(expires_at);