package eventprocessing

import (
	"fmt"

	"crawler/internal/executor/config"
	"crawler/pkg/errors"
	"crawler/pkg/headers"
	"crawler/pkg/models"
	"crawler/pkg/urls"

	"github.com/temoto/robotstxt"
	"go.uber.org/zap"
)

func (ep *EventProcessor) getRobotsTxt(
	domain string,
) (*robotstxt.RobotsData, error) {
	robotsUrl := fmt.Sprintf(
		"https://%s/robots.txt",
		domain,
	)
	zap.S().Debugw("Gettings robots.txt from url", "url", robotsUrl)
	resp, err := ep.httpClient.R().
		SetTimeout(config.C.Executor.RobotsTxtTimeout).
		Get(robotsUrl)
	if err != nil {
		return nil, err
	}

	return robotstxt.FromStatusAndBytes(resp.StatusCode(), resp.Bytes())
}

func checkRobotsTxt(
	logger *zap.SugaredLogger,
	robotsData robotstxt.RobotsData,
	requestUrl string,
	headlessStrategy models.HeadlessStrategy,
) (bool, error) {
	var path string
	link, err := urls.ParseRawURL(requestUrl)
	if err != nil {
		return false, err
	}
	path = link.Path
	simpleGroup := robotsData.FindGroup(headers.SimpleUserAgent)
	headlessGroup := robotsData.FindGroup(headers.HeadlessUserAgent)

	headlessAllowed := headlessGroup == nil || headlessGroup.Test(path)
	simpleAllowed := simpleGroup == nil || simpleGroup.Test(path)
	switch headlessStrategy {
	case models.HeadlessStrategySmart:
		return simpleAllowed && headlessAllowed, nil
	case models.HeadlessStrategyTrue:
		return headlessAllowed, nil
	case models.HeadlessStrategyFalse:
		return simpleAllowed, nil
	default:
		logger.Errorw(
			"Unexpected headless strategy",
			"strategy",
			headlessStrategy,
		)
		return false, errors.NewUnexpectedError(
			"Unexpected headless strategy",
			nil,
		)
	}
}
