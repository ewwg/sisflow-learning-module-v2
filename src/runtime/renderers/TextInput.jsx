import { useState } from "react";
import { track } from "../telemetry";


export default function TextInput({
    config
}) {


    const [text,setText] = useState("");

    const [result,setResult] = useState(null);



    function submit(){


        track(
            "text_answer",
            {
                text
            }
        );



        setResult(
            config.reaction.success
        );

    }



    return (

        <div>


            <h3>
                {config.question}
            </h3>



            <textarea

                value={text}

                onChange={
                    e=>setText(e.target.value)
                }

            />



            <br/>


            <button
                onClick={submit}
            >

                Ответить

            </button>



            {
                result &&
                <p>
                    {result}
                </p>
            }


        </div>

    );


}