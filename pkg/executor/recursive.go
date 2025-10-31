package executor

type RecursiveRequest struct {
	ExecutorRequest

	// Selects max number of URs will be scraped from domain
	MaxUsefulUrls int `query:"max_useful_urls" `

	// Controls number of iterations of the scraping process
	Depth      int  `query:"depth"       `
	StableURLs bool `query:"stable_urls" `
}

func (r *RecursiveRequest) GetBaseRequest() *ExecutorRequest {
	return &r.ExecutorRequest
}

var _ Request = (*RecursiveRequest)(nil)

func (r *RecursiveRequest) ConvertToSingleRequest() ExecutorRequest {
	baseRequest := r.ExecutorRequest
	// NOTE(nrydanov): Only single requests are supposed to be used for now
	// NOTE(nrydanov): If request is proxied via Executor, then robots will
	// be checked by him
	baseRequest.SkipRobotsCheck = true
	return baseRequest
}

func (r *RecursiveRequest) GetRecursiveRequest() *RecursiveRequest {
	return r
}
