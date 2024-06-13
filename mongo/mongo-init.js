db = db.getSiblingDB('crawler_cache');

db.createCollection('fast_rotate');
db.createCollection('robots');
db.createCollection('rotate');

db.fast_rotate.createIndex(
    {"last_modified": 1},
    {"expireAfterSeconds": 345600}
);

db.rotate.createIndex(
    {"last_modified": 1},
    {"expireAfterSeconds": 345600}
);

db.robots.createIndex(
    {"last_modified": 1},
    {"expireAfterSeconds": 86400}
);