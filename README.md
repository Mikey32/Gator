This application will require postgres and go installed.

To install run "go build -o gator" from your CLI

You'll need to set up a config file with the correct postgres string. Adjust your login and password if necessary.

gator 
login <user>: logs in as user.
register <user> register's user
reset: reset's and wipes teh data
users: Displays users
agg <time>: pulls feeds at <time> intervals 
addFeed: adds feed for current logged in user
