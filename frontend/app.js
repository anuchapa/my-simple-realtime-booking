
function book(event) {
    const bookingElement = event.target
    console.log(bookingElement.id)
    bookingElement.innerText = `Booked`;
    postJSON("http://localhost:5577/book", { seat_number: Number(bookingElement.id) })
        .catch(e => console.error("fail", e.message));
}

async function getSeatStatus() {
    return await getJSON("http://localhost:5577/seat")

}

async function main() {
    const bookingDiv = document.getElementById('bookingDiv');
    const seat = await getSeatStatus()
    console.log(seat)
    for (let i = 0; i < seat.length; i++) {
        const bookingRow = document.createElement('div');
        bookingRow.className = 'bookingRow';
        for (let j = 0; j < seat[i].length; j++) {
            console.log(seat[i][j])
            const bookingElement = document.createElement('button');
            bookingElement.id = (i * 5 + j + 1).toString()
            bookingElement.innerText = seat[i][j] ? "Booked" : `Seat ${i * 5 + j + 1}`;
            bookingElement.className = 'booking';
            bookingElement.addEventListener("click", book)
            bookingRow.appendChild(bookingElement);
        }
        bookingDiv.appendChild(bookingRow);
    }





    const ws = new WebSocket("ws://localhost:5577/ws");
    ws.onmessage = (e) => {
        //console.log(e.data);
        const jsonObj = JSON.parse(e.data);
        console.log(jsonObj);
        const bookingElement = document.getElementById(jsonObj.seat_number);
        bookingElement.innerText = jsonObj.status ? "Booked" : `Seat ${jsonObj.seat_number}`
    }

}

async function postJSON(url, data) {
    const res = await fetch(url, {
        method: "POST",
        headers: {
            "Content-Type": "application/json"
        },
        body: JSON.stringify(data)
    });

    // handle non-2xx
    if (!res.ok) {
        const err = await res.text();
        throw new Error(err);
    }

    //return res.json(); // หรือ res.text()
}

async function getJSON(url) {
    const res = await fetch(url, {
        method: "GET",
        headers: {
            "Content-Type": "application/json"
        },
    });

    // handle non-2xx
    if (!res.ok) {
        const err = await res.text();
        throw new Error(err);
    }

    return res.json(); // หรือ res.text()
}


main()