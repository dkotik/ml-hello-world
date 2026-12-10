# Machine Learning Hello World

A simplest example of an educational neural network machine learning algorithm.

## Test Data

Test data is stored in gzipped IDX format was acquired from [torrent](https://academictorrents.com/details/ce990b28668abf16480b8b906640a6cd7e3b8b21).

## Evaluation Metrics

- Overall accuracy: the proportion of correct predictions.
- Sensitivity: the proportion of confidence on positive predictions. Or: the proportion of positive calls that are actually positive. Or True Positive Rate (TPR, aka "recall"): the number of true positives divided by the sum of true positives and false negatives.
- Specificity: the inverse proportion of confidence on negative predictions. Or True Negative Rate (TNR): the number of true negatives divided by the same of true negatives and false positives. Or Positive Predictive Value (PPV, aka "**precision**"), the number of true positives divided by the sum of true positives and false positives.
- Prevalence: proportion of positives. **Precision** depends on prevalence. Higher prevalence implies higher precision even when guessing.

Metrics are constructed using quadrants of the confusion matrix below. Different kinds of models should be evaluated using different sets of metrics. For example, airplane maintenance models should value specificity more, because false positives will undergo extra maintenance, which is better than a plane crashing due to under-maintenance. Cancer treatment models are different: over-predicting can kill the patient by misdiagnosis.

### Confusion Matrix

|                    | Actually Positive | Actually Negative |
|--------------------|-------------------|-------------------|
| Predicted Positive | True Positive     | False Positive    |
| Predicted Negative | False Negative    | True Negative     |

## Additional exercises

- [ ] Implement [k-Nearest-Neighbors](https://en.wikipedia.org/wiki/K-nearest_neighbors_algorithm) algorithm
- [ ] Implement [Random Forest](https://en.wikipedia.org/wiki/Random_forest) algorithm
  - Example: https://github.com/fxsjy/RF.go

## Resources

- Other Golang machine learning implementations:
  - https://github.com/sjwhitworth/golearn/tree/master
