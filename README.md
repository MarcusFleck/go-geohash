# go-geohash
Geohash encoder and decoder implementation of the  [CTA-5009-A](https://www.cta.tech/standards/cta-5009-a/) specification.

### Geohash Length
Geohash Length can be determined by selecting the desired precision:

|Geohash Length| Lat Precision| Long Precision| km Precision| Miles Precision|
|-|-|-|-|-|
|1| 23°| 23°| 2500 km| 1600 mi|
|2| 2.8°| 5.6°| 630 km| 390 mi|
|3| 0.7°| 0.7°| 78 km| 48 mi|
|4| 0.087°| 0.18° | 20 km| 12 mi|
|5| 0.022°| 0.022°| 2.4 km |1.5 mi|
|6| 0.0027°| 0.0055°| 0.61 km| 0.38 mi|
|7| 0.00068°| 0.00068°| 0.076 km| 0.047 mi|
|8| 0.000085°| 0.00017°| 0.019 km| 0.012 mi|
|9| 0.000021°| 0.000021°| 0.0023 km| 0.0014 mi|
