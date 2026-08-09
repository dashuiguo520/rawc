import {
    useState
} from "react";


import "./style.css";



function App(){


    const [userid,setUserid]
    =
    useState("");



    const [passwd,setPasswd]
    =
    useState("");



    const [logs,setLogs]
    =
    useState<string[]>([]);



    const [socket,setSocket]
    =
    useState<WebSocket|null>(null);




    function addLog(
        text:string
    ){

        setLogs(
            old=>[
                ...old,
                text
            ]
        );

    }





    function connect(){


        const ws =
        new WebSocket(
            "ws://127.0.0.1:8080/ws"
        );



        ws.onopen=()=>{


            addLog(
                "Gateway connected"
            );


            setSocket(ws);


        };



        ws.onmessage=(event)=>{


            addLog(
                event.data
            );


        };



        ws.onerror=()=>{


            addLog(
                "WebSocket error"
            );


        };


        ws.onclose=()=>{


            addLog(
                "Gateway disconnected"
            );


        };

    }






    function login(){


        if(!socket){


            addLog(
                "Please connect first"
            );


            return;

        }



        socket.send(
            JSON.stringify({

                type:"login",

                userid:userid,

                passwd:passwd

            })
        );



        addLog(
            "Login request sent"
        );


    }





    return (

        <div className="container">


            <h1>
                rAthena Web Client
            </h1>



            <button
                onClick={connect}
            >
                Connect Gateway
            </button>




            <div>


                <input

                    placeholder="userid"

                    value={userid}

                    onChange={
                        e=>setUserid(
                            e.target.value
                        )
                    }

                />


                <input

                    placeholder="password"

                    type="password"

                    value={passwd}

                    onChange={
                        e=>setPasswd(
                            e.target.value
                        )
                    }

                />


            </div>




            <button
                onClick={login}
            >

                Login

            </button>




            <h3>
                Logs
            </h3>



            <div className="log">


                {
                    logs.map(
                        (v,i)=>(

                            <div key={i}>
                                {v}
                            </div>

                        )
                    )
                }


            </div>


        </div>

    );


}


export default App;