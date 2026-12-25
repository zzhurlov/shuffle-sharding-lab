# Shuffle Sharding Lab

Regular and Shuffle sharding approaches were compared.
I tried to deep into the shuffle sharding algorithm from article: https://builder.aws.com/content/3F06NpJ8YeoIGP8VHTw4n81pFn8/workload-isolation-using-shuffle-sharding

Both of approaches has the same distrubition pattern - Round Robin

Regular approach, when each server is into one shard and requests distributed across the servers in each shard.
```
---Virtual Servers---
name:ns0.lab.test
name:ns1.lab.test
name:ns2.lab.test
name:ns3.lab.test
name:ns4.lab.test
name:ns5.lab.test
name:ns6.lab.test
name:ns7.lab.test
name:ns8.lab.test

---Shards---
choosen strategy: 1 // Regular
Shard 0

Clients
youtube.com

Servers
ns0.lab.test, load:60/400
ns3.lab.test, load:60/400
ns6.lab.test, load:60/400

Shard 1

Clients
vk.com
chatgpt.com

Servers
ns1.lab.test is down((
ns4.lab.test is down((
ns7.lab.test is down((

Shard 2

Clients
facebook.com

Servers
ns2.lab.test, load:40/400
ns5.lab.test, load:40/400
ns8.lab.test, load:40/400
```
And we see that Shard 1 has problem with handling request and become down. So problem from one client can touch other clients. In our example clients "ChatGPT" and "VK" have the same shard and don't have alive server. 

Shuffle approach, that allows for each client create his own shard.
```
---Virtual Servers---
name:ns0.lab.test
name:ns1.lab.test
name:ns2.lab.test
name:ns3.lab.test
name:ns4.lab.test
name:ns5.lab.test
name:ns6.lab.test
name:ns7.lab.test
name:ns8.lab.test

---Shards---
choosen strategy: 2
Shard 6731378179488702646

Clients
chatgpt.com

Servers
ns8.lab.test is down((
ns5.lab.test is down((
ns2.lab.test is down((

Shard -6527452947843447996

Clients
vk.com

Servers
ns7.lab.test, load:110/400
ns5.lab.test is down((
ns6.lab.test, load:50/400

Shard 2291719060976046539

Clients
facebook.com

Servers
ns8.lab.test is down((
ns5.lab.test is down((
ns1.lab.test, load:40/400

Shard 5467729505989851666

Clients
youtube.com

Servers
ns8.lab.test is down((
ns3.lab.test, load:60/400
ns7.lab.test, load:110/400
```
So we see that client "ChatGPT" has a lot of requests and servers from his shard cannot handle all of this requests and shard become down. But other clients still have alive servers in their shards.
