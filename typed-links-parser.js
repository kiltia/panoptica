const _ = require('lodash')
    , { removeNewlines, norm_name } = require('orb-utils/clean-utils')
    ;



/**
 * Return function that extracts social links of a given type
 * Lookup links by substring in URL and regular expression
 */
const findUrls = ({substr, re, skip}) => function(urlArray, html) {
    let parsedUrls = urlArray.filter(({url}) => url.indexOf(substr) >=0 ).map(({url}) => url).map(removeNewlines);
    if (parsedUrls.length) return _.uniq(parsedUrls);
    if (!html) return [];

    let match, urls = [];
    while ((match = re.exec(html)) !== null) urls.push(match[1]);
    const filtered = urls.filter(url => !skip || !url.match(skip));
    return _.uniq(filtered);
}


/**
 * Return function that extracts Instagram links
 */
const findInstagramUrls = findUrls({
    substr: 'instagram.com/',
    re: /href=(?:"|')(https?:\/\/(?:www\.)?(?:instagram.com|instagr.am|instagr.com)\/[^"'\s\r\n]+)(?:"|'|\s|\r\n|\r|\n)/ig
});



/**
 * Return function that extracts LinkedIn links
 */
const findLinkedinUrls = findUrls({
    substr: 'linkedin.com/',
    re: /href=(?:"|')(https?:\/\/(?:www\.)?(?:linkedin.com|linked.in)\/(in|pub|profile)\/[^"'\s\r\n]+)(?:"|'|\s|\r\n|\r|\n)/ig
});


/**
 * Return function that extracts Facebook links
 */
const findFacebookUrls = findUrls({
    substr: 'facebook.com/',
    re: /href=(?:"|')(https?:\/\/(?:www\.)?facebook.com\/(?:#!\/)?(?:pages\/)?[^"'\s\r\n]*)(?:"|'|\s|\r\n|\r|\n)/ig,
    skip: /facebook.com\/(plugins|media|events|images|video|careers|policies|create|legal|facebook|sharer.php\?|login.php\?|photo.php\?|video.php\?)\//i
});


/**
 * Return function that extracts Youtube links
 */
const findYoutubeUrls = findUrls({
    substr: 'youtube.com/',
    re: /href=(?:"|')(https?:\/\/(?:www\.)?youtube.com\/[^"'\s]*)(?:"|'|\s|\r\n|\r|\n)/ig
});


/**
 * Return function that extracts Twitter links
 */
const findTwitterUrls = findUrls({
    substr: 'twitter.com/',
    re: /href=(?:"|')(https?:\/\/(?:www\.)?twitter.com\/(?:#!\/)?(?:@)?[^"'\s]*)(?:"|'|\s|\r\n|\r|\n)/ig
});


/**
 * Return function that extracts Google Plus links
 */
const findGoogleplusUrls = findUrls({
    substr: 'plus.google.com/',
    re: /href=(?:"|')(https?:\/\/(?:www\.)?plus.google.com\/[^"']*)(?:"|'|\s|\r\n|\r|\n)/ig
});


/**
 * Return function that extracts Pinterest links
 */
const findPinterestUrls = findUrls({
    substr: 'pinterest.com/',
    re: /href=(?:"|')(https?:\/\/(?:www\.)?pinterest.com\/(?:#!\/)?(?:follow\/)?[^"'\s]*)(?:"|'|\s|\r\n|\r|\n)/ig
});


module.exports = {
    findFacebookUrls,
    findYoutubeUrls,
    findTwitterUrls,
    findPinterestUrls,
    findGoogleplusUrls,
    findInstagramUrls,
    findLinkedinUrls
}
