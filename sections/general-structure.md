This is a very simple platform for friends

I dont want to include way too many things NOR i want to add unnecessary complexity

You must avoid writing one liners
You must avoid writting everything in one file
You must recycle the components and things that you added
And you must make it simple.

That means

- NO any
- NO classes
- Generally a more functional and imperative approach
- Generics allowed for base functions

# general behavior for the basic structure

For the api connections you should define it in a folder called
lib/api/
every group must have its own separate file.
there must be a base.ts file for the lib/api so that you can define the
basic API connectiosn that require the usage of the token.
The token must be stored in the localstorage.

# things that you have

You have tailwind available

# style guidelines

Here comes the most simple task of all.

- avoid using emojis, it would be preferable for you to create an svg
- use red and black, make it cyberpunk looking arasaka style.
- the letters can be written with white
- blue and green is allowed
- the red is used for lines, which it must be combined

- Dont add animations unless asked.
- make it responsive, a lot of users will be using it on their phones like iphones and samsung s22 plus

# obvious stuff

the templates have everything they will have almost everything that you will require
we dont want the server to be rendering new stuff or to be doing anything elementos
in this case the frontend will just ask for the backend the information
and it will be rendered in the frontend side.

That means that you shouldnt be changing the backend unless asked. If there is some kind of bug that you found, you will notify me. You can also write the problem inside of a text file

Generally everything must be written in english

Obviously for text content thats going to be displayed you must preprocess
it so we dont have any kind of xss vulnerability.
That means that you will replace < and > for &lt; and &gt;

there is some contents that needto be rendered in markdown for that
you will use https://github.com/markedjs/marked
(install it on the vendors and zip it in vendors)\

the background image can be darkened or diffuminated if there is content thats going to appear on top
