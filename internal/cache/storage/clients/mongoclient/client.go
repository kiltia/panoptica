package mongoclient

// TODO(evgenymng): MongoDB caching

type MongoClient struct {
    Client interface{}
    Db interface{}
}

func New() *MongoClient {
    return nil
}
