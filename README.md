Gator project from Boot.dev

This program is built on :
-GO version go1.26.3
-psql (PostgreSQL) 18.4
-goose version: v3.27.1
-sqlc v1.31.1

to install please run the command "go install Gator" in the CLI
In the home directory make a gatorconfig.json file
{"db_url":"postgres://postgres:postgres@localhost:5432/gator?sslmode=disable","current_user_name":""}
the db_url is the adress of the local database and the current user is the registered user currently using the program

the program has a few command that can be run Gator "command" "arg"
register "username" --register a new user
login "username" --login as a registered user
reset --no arg required-- --wipes out the database
user --no arg required-- --prints all the registered user
agg "time between scrapes" scrape feeds of all the followed url by the current user
addfeed "feed's name" "url" --add a feed to the db, the user automatically follows the feed he added.
feeds --no arg required-- --list out who added which feed
follow "url" -- follows a feed that already exist the in db
unfollow "url" unfollow a feed
following --no arg required-- "list out all the feed followed by the user"
browse "number of feed" prints the title and description of the followed feed that are being aggregated





