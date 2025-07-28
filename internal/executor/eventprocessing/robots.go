package eventprocessing

import (
	"errors"

	"crawler/pkg/headers"
	"crawler/pkg/models"
	"crawler/pkg/urls"

	"github.com/temoto/robotstxt"
)

func checkRobotsTxt(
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
		return false, errors.New("unexpected headless strategy")
	}
}
