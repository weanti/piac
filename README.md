# *P*arts *I*nventory *a*nd *C*onfiguration
This is a small web based inventory application, specifically designed for storing bicycle spare parts for hobbiist mechanics.

# Design goals
The main priorities are very low resource usage and using a minmal set of HTML features for maximum compatbility.
This application works with full featured browsers like Firefox and basic ones like netsurf, dillo and even links.
However it is web based it is a single user application, because it uses a single file (SQLite) database. This is also
a strenght. This makes it highly portable: just copy the database file and the image file folder (later on this one)
to another machine and it is ready to be used. Windows, Linux, OpenBSD are tested.

# Usage
TODO: how to use: new db, existing db, templates directory, images directory

limitations:
- image folder
- lists are single page
- no search field
- no automatic redirects
- Condition is displayed differently on Parts page and on edit page
- numbers: only non negative integer
- fields length are restricted


