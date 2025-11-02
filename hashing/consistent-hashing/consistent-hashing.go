package consistent_hashing

import (
	"fmt"
	"math/rand/v2"
	"strconv"
)

var serversCount = 0

type ServerStore map[int]map[string]string // {[userid]: [{k: v}]}

type HashRing struct {
	serverId string
	store    ServerStore
	next     *HashRing
}

func hashFunction(id int) int {
	return id % serversCount
}

func getServerId(suffix int) string {
	return "c" + strconv.Itoa(suffix)
}

func genRandomNum(n int) int {
	return rand.IntN(n)
}

func (h *HashRing) setKey(userId int, key string, value string) {
	fmt.Printf("%d, %s, %s\n", userId, key, value)
	cacheServerId := getServerId(hashFunction(userId))
	currServer := h
	for range serversCount { // to avoid cyclic looping
		if currServer == nil {
			break
		}
		if (*currServer).serverId == cacheServerId {
			break
		}
		currServer = currServer.next
	}
	if currServer == nil {
		fmt.Println("Error: server not found for setting key")
		return
	}
	if (*currServer).store[userId] == nil {
		(*currServer).store[userId] = make(map[string]string)
	}
	(*currServer).store[userId][key] = value
	fmt.Printf("Key set successfully on server %s\n", (*currServer).serverId)
}

func (h *HashRing) getKey(userId int, key string) string {
	cacheServerId := getServerId(hashFunction(userId))
	currServer := h
	for range serversCount {
		if currServer == nil {
			break
		}
		if (*currServer).serverId == cacheServerId {
			break
		}
		currServer = currServer.next
	}
	if currServer == nil {
		return ""
	}
	if (*currServer).store[userId] == nil {
		return ""
	}
	return (*currServer).store[userId][key]
}

func (h *HashRing) displayServers(serversCount int) {
	currServer := h
	fmt.Println("Total servers:", serversCount)
	for range serversCount {
		fmt.Printf("%s, ", currServer.serverId)
		currServer = currServer.next
	}
	fmt.Println()
}

func (h *HashRing) addServer(serverId string) {
	currServer := h
	newServer := HashRing{
		serverId: serverId,
		store:    make(ServerStore),
		next:     (*currServer).next,
	}
	if serversCount == 0 {
		*currServer = newServer
	} else {
		(*currServer).next = &newServer
	}
	serversCount += 1
}

func (h *HashRing) removeServer(serverId string) {
	if serversCount == 0 {
		fmt.Println("no servers to remove")
		return
	}
	currServer := h
	var prevServer *HashRing
	found := false
	for range serversCount {
		if currServer == nil {
			break
		}
		if (*currServer).serverId == serverId {
			found = true
			break
		}
		prevServer = currServer
		currServer = currServer.next
	}
	if !found || currServer == nil {
		fmt.Println("server not found")
		return
	}
	// copy data into next available server ( if serversCount > 1)
	if serversCount > 1 {
		serversCount -= 1
		for userId := range (*currServer).store {
			for key := range (*currServer).store[userId] {
				fmt.Println("🤣", userId, key, (*currServer).store[userId][key])
				currServer.setKey(userId, key, (*currServer).store[userId][key])
			}
		}
		prevServer.next = currServer.next
	} else {
		// all data is lost if no next server available
		*h = HashRing{}
		serversCount = 0
	}
	fmt.Println("server removed successfully")
}

// entry function
func ConsistentHashing() {
	fmt.Println("*** Consistent Hashing Started ***")
	ring := HashRing{}
	for i := range 5 {
		ring.addServer(getServerId(i))
	}
	ring.displayServers(serversCount)
	userIds := []int{11, 14, 23, 46, 57, 34, 75, 235, 868, 232} // 10 users
	i := 1
	for _, userId := range userIds {
		for range genRandomNum(10) {
			ring.setKey(userId, strconv.Itoa(userId+i), strconv.Itoa(genRandomNum(1000)))
			i += 1
		}
		i = 1
	}
	if value := ring.getKey(14, "15"); value != "" {
		fmt.Printf("value for key 15 is %s\n", value)
	} else {
		fmt.Println("value not found")
	}
	ring.removeServer("c4")
	if value := ring.getKey(14, "15"); value != "" {
		fmt.Printf("value for key 15 is %s\n", value)
	} else {
		fmt.Println("value not found")
	}
	fmt.Println("*** Consistent Hashing Ended ***")
}
