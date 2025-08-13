const baseURL = 'http://localhost:5000/course'
fetch(baseURL).then(res => res.json()).then(data => displayData(data))

function displayData(data){
    document.querySelector("pre").innerHTML = JSON.stringify(data,null,2);
}