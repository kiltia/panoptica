package executor

type BaseMapReduceRequest struct {
	ExecutorRequest

	// Selects max number of URs will be scraped from domain
	MaxUsefulUrls int `query:"max_useful_urls" copier:"must,nopanic"`

	// Controls number of iterations of the scraping process
	Depth      int  `query:"depth"       copier:"must,nopanic"`
	StableURLs bool `query:"stable_urls" copier:"must,nopanic"`
}

type WebVerifierRequest = BaseMapReduceRequest

func (r *BaseMapReduceRequest) GetBaseRequest() *ExecutorRequest {
	return &r.ExecutorRequest
}

var _ Request = (*BaseMapReduceRequest)(nil)

func (r *BaseMapReduceRequest) ConvertToSingleRequest() ExecutorRequest {
	request := r.ExecutorRequest
	// NOTE(nrydanov): Only single requests are supposed to be used for now
	request.ExecutionMode = ExecutionModeSingle
	// NOTE(nrydanov): If request is proxied via Executor, then robots will
	// be checked by him
	request.SkipRobotsCheck = true
	return request
}
