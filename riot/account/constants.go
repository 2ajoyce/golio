package account

const (
	endpointBase         = "/riot"
	endpointAccountBase  = endpointBase + "/account/v1"
	endpointAccountsBase = endpointAccountBase + "/accounts"
	endpointGetByPUUID   = endpointAccountsBase + "/by-puuid/%s"
	endpointGetByRiotID  = endpointAccountsBase + "/by-riot-id/%s/%s"
	endpointGetMe        = endpointAccountsBase + "/me"
	endpointActiveShards = endpointAccountBase + "/active-shards/by-game/%s/by-puuid/%s"
	endpointActiveRegion = endpointAccountBase + "/region/by-game/%s/by-puuid/%s"
)
