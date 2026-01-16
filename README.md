# Static HTTP server 

This is a (very) lightweight web server written in Go. It can be deployed
arbitrarily to any system and merely presents a directory listing of random
data. 

 ./statikweb -p <port> 

This will run the server on a port. 

You will then be able to navigate to the server and retrieve data: 

http://localhost:<port>/