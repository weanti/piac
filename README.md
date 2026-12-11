# *P*arts *I*nventory *a*nd *C*onfiguration
This is a small web based inventory application, specifically designed for storing bicycle spare parts for hobbyst bike mechanics.
It is self hosted and single user.

# Goals
The main priorities are very low resource usage and high portability. No script, very few CSS and a small subset of
HTML features are used.
This application works with full featured browsers like Firefox and basic ones like netsurf, dillo and even links.
Even though it is web based, it is a single user application. This makes it highly portable: just copy the database file, the web folder and the image file folder (later on this one) to another machine and it is ready to be used. Windows, Linux, OpenBSD are tested.

# Features
* Portable across OSes: tested on Linux, OpenBSD, (Windows TBD)
* Resource friendly: uses a couple of MegaBytes of your precious RAM, especially if you use a lightweight browser
* Portable data: just grab some files (the database, the HTML and the images) copy them and use them without any further configuration
* Single user: it is web based, but it is not intended to be used simultaneously by several users

# Usage

On a UNIX like system:
./piac <name_of_the_database_file>

Open your browser with the following address: http://localhost:8080

Just press CTRL+C to stop the application.

## Database
It uses SQLite, a single file database. This contributes to the data portability and simple configuration.
The program requires a single filename as a parameter, the database file. It is created if the file does not exist.

## Stored data
### Parts ###
Brand: text
Model: text
Description: text
Price: non negative number
Image: text. Any image file in "images" folder. 
Size: text. Free text, describing the size specific to the spare part. e.g. XS/S/M/L/XL in for frames, 559, 622 for rims, 35-622, 40-622, ... for tyres, etc.
Color: text. Free text.
Condition: text. Selectable values: broken: parts that may be only used for spare parts like springs, bolts, cages, ...; worn: ugly, but usabe; used: usable; like new: new or used that looks decent.

### Configuration ###
A set of Parts can be combined e.g. a collection of Parts make a full bicycle. This is what I call a Configuration.
Name: text. e.g. Peter's commuter, Susan's road bike (Trek), etc.
Description: text. A longer description.
Additional price: non negative number. Any other price (combined) beyond the price of the parts. e.g. delivery costs of parts, cost of new frame paint, etc.
Additional price description: text. Longer description of the additional costs.
Price: number. This is a calculated value, the sum of Parts.
Parts included: list. Included parts are marked with checked checkboxes. Not included parts are displayed with unchecked checkboxes.

### Images ###
Images are not stored in the database for performance reasons. The folder must have the name "images" and must be next to the application. 

### HTML pages ###
The HTML and CSS files are stored in web/template and web/static folders. The web folder must be next to the application.

# Known Issues, limitations #
* Image and web folders must be next to the application. It is possible to run the application on a separate PC, in that case the image folder is tricky to use.
* The list of Parts and Configurations are displayed on a single page, not as a multipage list.
* There is no search functionality.
* Concurrent usage is not advised.
* After saving a new item the Part/Configurations page is displayed. Refreshing the page at this point multiplies the last saved item.
* Configurations page shows a simplified list of Parts included in a configuration. In this list the Condition field's values are named differently than 
  on the edit page. 
* Some browsers do not show the up to date list after saving a new item e.g. links and Dillo. In this case reloading the page may help. These browsers 
  may not duplicate data after refreshing.
* Images are scaled down, they may be displayed with a different aspect ratio.
