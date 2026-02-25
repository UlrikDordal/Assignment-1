##Info

The API has the ability to show the status, as in whther or not its currently running. It can show the information about a country and the exchange rate of the neightboring countries. 

## How to Build

The projectc is hosted on render, but can also be built and ran on local systems as well. This is done by running the program from any file editor. And checking the corresponding websites:


## How to use

The API is accessed by using these endpoints. 

GET /countryinfo/v1/status
GET /countryinfo/v1/info/
GET /countryinfo/v1/exchange/

You have to add ?code="" to the end of the URL, Where "" is the 2 letter country code. 

This one simply checks the statu, as in wether or not the service is online or not. 
GET /countryinfo/v1/status

The second allows you to see information about a certain country
So country for norway would be:
http://localhost:8080/countryinfo/v1/info/?code=NO

This one allows you to see the exchange rates for neighbouring countries.
And for exchange would be 
GET http://localhost:8080//countryinfo/v1/exchange/code=NO









