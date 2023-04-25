TODO: add stuff
##Table of contents
1. [ Introduction ](#1-introduction)
2. [ How to build. ](#2-how-to-build)
3. [Endpoints ](#3-endpoints)
   1. [current Renewable](#current-renewables)
   2. [history Renewables](#history-renewables)


<a name="intro"></a>
## 1. Introduction
Assignment 2 is a server that gives information about renewable energy status for countries.
The server offers two endpoints that servers current and historic data respectively these endpoints
are:
```
energy/v1/renewables/history/
energy/v1/renewables/current/
```
The server also supports the registration of webhooks which it stores in a firestore database.
<br />
The server also has a status endpoint which serves diagnostics of the service. <br />
the enpoints for these two  services are:
```
energy/v1/notifications/
energy/v1/status/
```
<a name="build"></a>
## 2 How to build
Rebuild and run docker in background
```
sudo docker compose build
sudo docker compose up -d
```
The application will now run on port 8080
<a name="endpoint"></a>
## 3 endpoints
This section will give an introduction into what the endpoints do and how to use them

###Current renewables
Current renewables is an endpoint that serves to give the user the "current" status of renewable energy
for a given country. Current is defined as the most recent entries into the dataset, which as of typing this
is 2021.

an example request for a given country can be: <br />
**energy/v1/renewables/current/nor**

which gives the response in json format as:
````json
[
    {
        "Name": "Norway",
        "Code": "NOR",
        "Year": 2021,
        "Renewable": 71.558365
    }
]
````
this endpoint can also be queried for the countries neighbours using requests like: <br />
**energy/v1/renewables/current/nor?neighbours=true** <br />
which gives the expected result: <br />
````json
[
    {
        "Name": "Norway",
        "Code": "NOR",
        "Year": 2021,
        "Renewable": 71.558365
    },
    {
        "Name": "Finland",
        "Code": "FIN",
        "Year": 2021,
        "Renewable": 34.61129
    }
]
````
###History Renewables
History renewables is an endpoint that enables queries of a country's historic renewable status
The endpoint can be requested for specific countries or for averages of all countries <br />
Example request for information about a single country:
**energy/v1/renewables/history/nor** <br />
which returns:
````json
[
    {
        "Name": "Norway",
        "Code": "NOR",
        "Year": 1965,
        "Renewable": 67.87996
    },
    {
        "Name": "Norway",
        "Code": "NOR",
        "Year": 1966,
        "Renewable": 65.3991
    },
    ...
    {
        "Name": "Norway",
        "Code": "NOR",
        "Year": 2021,
        "Renewable": 71.558365
    }
]
````
if no country is specified the method returns averages for all countries in the format:
````json
[    
    {
        "name": "Chile",
        "isoCode": "CHL",
        "percentage": 21.68958424561404
    },
    {
        "name": "Germany",
        "isoCode": "DEU",
        "percentage": 4.983359357894738
    },
    {
        "name": "Netherlands",
        "isoCode": "NLD",
        "percentage": 1.7173033947438596
    },
    ...
]
````


