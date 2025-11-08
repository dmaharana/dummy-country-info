- create a web app with golang backend
    - chi router
    - zerolog
- two endpoints
    - /api/list/country - provide list of countries based on partial match of query parameter
    - /api/info/country - provide information on a country based on country name received in the query parameter
    - make sure the matches are case insensitive

type Country struct
    CountryName str `json:country_name`

type CountryInfo struct
    CapitalCityName str `json:capital_city_name`
    MoneyUnit str `json:money_unit`
    Population int `json:population`

// dummy data

