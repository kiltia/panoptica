from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.model_selection import train_test_split
from sklearn.linear_model import LogisticRegression
from sklearn.pipeline import FeatureUnion
from sklearn import metrics
from yarl import URL

import pandas as pd
import numpy as np
import typer
import json
import re
import os

app = typer.Typer()


def extract_useful_urls(crawled_pages):
    crawled_pages = json.loads(crawled_pages.replace("'", ""))
    useful_urls = []
    for page in crawled_pages:
        useful_urls.append(page["final_url"])
    if len(crawled_pages) != 0:
        return list(set(useful_urls))
    else:
        return None


# NOTE(sokunkov): Doesn't work. Need to add field anchor_text
# in field in match_mask_details
def extract_anchor_texts(crawled_pages):
    crawled_pages = json.loads(crawled_pages.replace("'", ""))
    useful_urls = []
    for page in crawled_pages:
        useful_urls.append(page["anchor_text"])
    if len(crawled_pages) != 0:
        return list(set(useful_urls))
    else:
        return None


def extract_target_urls(match_mask_details):
    match_mask_details = json.loads(match_mask_details)
    target_urls = []
    for _, field_match_details in match_mask_details.items():
        for _, matches in field_match_details["matches"].items():
            for match in matches:
                target_urls.append(match["url"])
    return list(set(target_urls))


def get_link_text(url) -> str:
    parsed_url = URL(url)
    url = f"{parsed_url.path} {parsed_url.query_string} {parsed_url.fragment}"
    url = re.sub(r"[\W_]", " ", url)
    url = re.sub(r"\s+", " ", url)
    url = url.strip()
    return url


def save_tfidf(tfidf_vectorizer, tokenizer_name, output_path):
    tfidf_params = {
        "features": tfidf_vectorizer.get_feature_names_out(),
        "idf": tfidf_vectorizer.idf_,
        "tokenizer_name": tokenizer_name,
        "tokenizer_params": json.dumps(
            {
                "lowercase": tfidf_vectorizer.lowercase,
                "min_n_gram_len": tfidf_vectorizer.ngram_range[0],
                "max_n_gram_len": tfidf_vectorizer.ngram_range[1],
                "offset": 1,
            }
        ),
    }
    with open(os.path.join(output_path), "w") as f:
        json.dump(tfidf_params, f)


@app.command()
def preprocessing(input_file: str, output_file: str):
    df = pd.read_csv(input_file)
    target_urls = df.match_mask_details.apply(extract_target_urls).tolist()
    useful_urls = df.crawled_pages.apply(extract_useful_urls).tolist()
    anchor_texts = df.crawled_pages.apply(extract_anchor_texts).tolist()
    texts, path_texts, labels = [], [], []
    for i in range(len(useful_urls)):
        if useful_urls[i] is not None:
            for link in useful_urls[i]:
                text = anchor_texts[i]
                path_text = get_link_text(link)
                if link in target_urls[i]:
                    label = 1
                else:
                    label = 0
                labels.append(label)
                texts.append(text)
                path_texts.append(path_text)
    new_df = pd.DataFrame({"path_text": path_texts, "text": texts, "label": labels})
    new_df.to_csv(output_file, index=False)
    print(f"{len(labels)} urls was successful getting from raw data")
    print(f"{sum(labels) / len(labels) * 100}% urls from dataset is target urls")


@app.command()
def train(
    input_file: str,
    max_one_model_features: int = 3000,
    lowercase=True,
    ngram_range: tuple = (2, 5),
    test_size: float = 0.2,
    max_iter: int = 2000,
    solver: str = "saga",
    output_dir: str = "models",
    path_fe_path: str = "path",
    text_fe_path: str = "text",
    logreg_path: str = "logreg.txt",
):
    df = pd.read_csv(input_file)

    tfidf_word_path = TfidfVectorizer(
        max_features=max_one_model_features, lowercase=lowercase
    )
    tfidf_char_path = TfidfVectorizer(
        analyzer="char",
        ngram_range=ngram_range,
        max_features=max_one_model_features,
        lowercase=lowercase,
    )
    feature_union_path = FeatureUnion(
        [("word", tfidf_word_path), ("char", tfidf_char_path)]
    )
    X_paths = feature_union_path.fit_transform(df.path_text.values)

    tfidf_word_text = TfidfVectorizer(
        max_features=max_one_model_features, lowercase=lowercase
    )
    tfidf_char_text = TfidfVectorizer(
        analyzer="char",
        ngram_range=ngram_range,
        max_features=max_one_model_features,
        lowercase=lowercase,
    )
    feature_union_text = FeatureUnion(
        [("word", tfidf_word_text), ("char", tfidf_char_text)]
    )
    X_texts = feature_union_text.fit_transform(df.anchor_text.values)

    X = np.concatenate((X_paths.toarray(), X_texts.toarray()), axis=1)
    X_train, X_test, y_train, y_test = train_test_split(
        X, df.label.values, test_size=test_size
    )
    clf = LogisticRegression(max_iter=max_iter, solver=solver).fit(X_train, y_train)

    X_pred = clf.predict(X_test)
    print(f"Accuracy: {metrics.accuracy_score(y_test, X_pred)}")
    print(f"F-1 score: {metrics.f1_score(y_test, X_pred)}")
    print(f"Recall: {metrics.recall_score(y_test, X_pred)}")
    print(f"Precision: {metrics.precision_score(y_test, X_pred)}")

    path_fe_dir = os.path.join(output_dir, path_fe_path, "tfidf")

    save_tfidf(tfidf_word_path, "word", os.path.join(path_fe_dir, "0.json"))
    save_tfidf(tfidf_char_path, "n-gram", os.path.join(path_fe_dir, "1.json"))

    text_fe_dir = os.path.join(output_dir, text_fe_path, "tfidf")

    save_tfidf(tfidf_word_text, "word", os.path.join(text_fe_dir, "0.json"))
    save_tfidf(tfidf_char_text, "n-gram", os.path.join(text_fe_dir, "1.json"))

    logreg_coefs = clf.coef_.tolist()[0]
    logreg_coefs.insert(0, clf.intercept_[0])
    with open(os.path.join(output_dir, logreg_path), "w") as f:
        json.dump(logreg_coefs, f)

    with open(os.path.join(output_dir, "info.json"), "w") as f:
        json.dump(
            {
                "path_feature_extractor_path": path_fe_path,
                "text_feature_extractor_path": text_fe_path,
                "logistic_regression_path": logreg_path,
            },
            f,
        )


if __name__ == "__main__":
    app()
