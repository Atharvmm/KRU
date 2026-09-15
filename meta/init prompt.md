@HLD.md @KRU - PRD.md @kru_hld_overview_v2.png 
I want you to start with the MVP of this product. We will be using local mysql. Currently we do not need to worry much about scaling (cloud/caching, k8s) as such, just need a working prototype of the product. 

Keep proper dedicated helper packages for DB connections, logging, notification, cache etc. Properly divide files and folders into Meaningful usecases (config, module (handler, usecase, repo), routes etc. I need free oAuth support for this app, so handle that accordingly. 

Give me the DDLs of the tables needed. Include necessary indexing, foreign keys, correct dataypes. I have installed redis insight and redis using brew. 

After completing the code Generation, list down the things I need to do before running the app for the first time. 

Repo: @KRU 