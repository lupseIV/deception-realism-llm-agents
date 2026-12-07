# Node classification for the hosting fleet; the profiles live in site/profile.
node default {
}
?web
?web node /^web\d+\./ {
?web   include profile::web
?backup   include profile::backup
?web }
